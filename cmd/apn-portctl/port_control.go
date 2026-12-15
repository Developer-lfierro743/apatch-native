package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

type PortMapping struct {
	Guest int
	Host  int
	Bind  string
}

type PortResponse struct {
	OK      bool          `json:"ok"`
	Message string        `json:"message"`
	PID     int           `json:"pid"`
	Ports   []PortMapping `json:"ports"`
}

func portRequest(path, command string) (PortResponse, error) {
	var response PortResponse

	conn, err := net.DialTimeout(
		"unix", path, 3*time.Second,
	)
	if err != nil {
		return response, fmt.Errorf(
			"port daemon unavailable: %w", err,
		)
	}
	defer conn.Close()

	if err := conn.SetDeadline(
		time.Now().Add(12 * time.Second),
	); err != nil {
		return response, err
	}

	if _, err := fmt.Fprintln(conn, command); err != nil {
		return response, fmt.Errorf(
			"request delivery uncertain; check port status before retrying: %w",
			err,
		)
	}

	decoder := json.NewDecoder(
		io.LimitReader(conn, 1024*1024),
	)

	if err := decoder.Decode(&response); err != nil {
		return response, fmt.Errorf(
			"operation outcome unknown; check port status before retrying: %w", err,
		)
	}

	return response, nil
}

func portControlCommand(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf(
			"usage: ports control SOCKET PING|STATUS|RELOAD",
		)
	}

	switch args[1] {
	case "PING", "STATUS", "RELOAD":
	default:
		return fmt.Errorf("unsupported control command")
	}

	response, err := portRequest(args[0], args[1])
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(response); err != nil {
		return err
	}

	if !response.OK {
		return fmt.Errorf(
			"daemon rejected request: %s",
			response.Message,
		)
	}

	return nil
}
