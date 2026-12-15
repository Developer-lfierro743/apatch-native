package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

type ControlResponse struct {
	OK      bool      `json:"ok"`
	Message string    `json:"message"`
	PID     int       `json:"pid"`
	Ports   []Mapping `json:"ports,omitempty"`
}

type ControlRequest struct {
	Command string
	Reply   chan ControlResponse
}

func startControl(
	path string,
	requests chan<- ControlRequest,
) (net.Listener, error) {

	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}

	if err := os.Chmod(path, 0600); err != nil {
		listener.Close()
		return nil, err
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			// Serialize control clients and bound resource usage.
			handleControl(conn, requests)
		}
	}()

	return listener, nil
}

func handleControl(
	conn net.Conn,
	requests chan<- ControlRequest,
) {
	defer conn.Close()

	if err := authorizePeer(conn); err != nil {
		log.Printf("CONTROL_ACCESS_DENIED: %v", err)
		return
	}

	conn.SetDeadline(time.Now().Add(10 * time.Second))

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 256), 4096)

	if !scanner.Scan() {
		return
	}

	command := strings.ToUpper(
		strings.TrimSpace(scanner.Text()),
	)

	respond := func(response ControlResponse) {
		response.PID = os.Getpid()
		json.NewEncoder(conn).Encode(response)
	}

	fields := strings.Fields(command)
	if len(fields) == 0 {
		respond(ControlResponse{
			OK:      false,
			Message: "empty command",
		})
		return
	}

	switch fields[0] {
	case "PING", "STATUS", "RELOAD":
		if len(fields) != 1 {
			respond(ControlResponse{
				OK:      false,
				Message: "unexpected command arguments",
			})
			return
		}

	case "ADD":
		if len(fields) != 2 && len(fields) != 3 {
			respond(ControlResponse{
				OK:      false,
				Message: "usage: ADD GUEST:HOST [BIND_ADDRESS]",
			})
			return
		}

	case "REMOVE":
		if len(fields) != 2 {
			respond(ControlResponse{
				OK:      false,
				Message: "usage: REMOVE HOST",
			})
			return
		}

	default:
		respond(ControlResponse{
			OK:      false,
			Message: "unknown command",
		})
		return
	}

	switch fields[0] {
	case "PING":
		respond(ControlResponse{
			OK:      true,
			Message: "PONG",
		})
		return

	case "STATUS", "RELOAD", "ADD", "REMOVE":
		// Process through the daemon's main event loop.

	default:
		respond(ControlResponse{
			OK: false,
			Message: fmt.Sprintf(
				"unknown command: %s", command,
			),
		})
		return
	}

	request := ControlRequest{
		Command: command,
		Reply:   make(chan ControlResponse, 1),
	}

	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()

	select {
	case requests <- request:
	case <-timer.C:
		respond(ControlResponse{
			OK:      false,
			Message: "daemon unavailable",
		})
		return
	}

	select {
	case response := <-request.Reply:
		respond(response)

	case <-timer.C:
		respond(ControlResponse{
			OK:      false,
			Message: "operation result unknown",
		})
	}
}
