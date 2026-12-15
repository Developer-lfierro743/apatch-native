package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	guestIP = "10.200.1.2"
	hostIP  = "127.0.0.1"
)

type Mapping struct {
	Guest int
	Host  int
	Bind  string
}

func validPort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > 65535 ||
		strconv.Itoa(n) != s {
		return 0, fmt.Errorf("invalid port: %q", s)
	}
	return n, nil
}

func loadMappings(path string) ([]Mapping, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var mappings []Mapping
	seen := make(map[int]bool)
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)

		if len(fields) < 1 || len(fields) > 2 {
			return nil, fmt.Errorf("invalid mapping: %s", line)
		}

		bind := hostIP

		if len(fields) == 2 {
			ip := net.ParseIP(fields[1])
			if ip == nil || ip.To4() == nil {
				return nil, fmt.Errorf(
					"invalid IPv4 bind address: %s", fields[1],
				)
			}
			bind = ip.To4().String()
		}

		parts := strings.Split(fields[0], ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid mapping: %s", line)
		}

		guest, err := validPort(parts[0])
		if err != nil {
			return nil, err
		}

		host, err := validPort(parts[1])
		if err != nil {
			return nil, err
		}

		if seen[host] {
			return nil, fmt.Errorf("duplicate host port: %d", host)
		}

		seen[host] = true
		mappings = append(mappings, Mapping{Guest: guest, Host: host, Bind: bind})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return mappings, nil
}

func forward(ctx context.Context, client net.Conn, port int) {
	defer client.Close()

	target := net.JoinHostPort(guestIP, strconv.Itoa(port))

	dialer := net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	guest, err := dialer.DialContext(ctx, "tcp4", target)
	if err != nil {
		log.Printf("guest connection failed: %v", err)
		return
	}
	defer guest.Close()

	done := make(chan struct{}, 2)

	copyStream := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, src)

		if tcp, ok := dst.(*net.TCPConn); ok {
			_ = tcp.CloseWrite()
		}

		done <- struct{}{}
	}

	go copyStream(guest, client)
	go copyStream(client, guest)

	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-ctx.Done():
			client.Close()
			guest.Close()
			return
		}
	}
}

func serve(
	ctx context.Context,
	listener net.Listener,
	mapping Mapping,
	limit chan struct{},
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for {
		client, err := listener.Accept()
		if err != nil {
			if ctx.Err() == nil && !errors.Is(err, net.ErrClosed) {
				log.Printf("listener error: %v", err)
			}
			return
		}

		select {
		case limit <- struct{}{}:
			wg.Add(1)

			go func(c net.Conn) {
				defer wg.Done()
				defer func() { <-limit }()
				forward(ctx, c, mapping.Guest)
			}(client)

		default:
			client.Close()
		}
	}
}

type ActiveListener struct {
	Mapping  Mapping
	Listener net.Listener
}

func run(path string) error {
	instance, err := acquireInstance(path + ".lock")
	if err != nil {
		return err
	}

	defer instance.Close()

	if err := recoverSocket(controlSocketPath(path)); err != nil {
		return fmt.Errorf("socket recovery: %w", err)
	}

	log.Println("APN_INSTANCE_LOCK_ACQUIRED")

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGTERM,
		syscall.SIGINT,
	)
	defer cancel()

	reload := make(chan os.Signal, 1)
	signal.Notify(reload, syscall.SIGHUP)
	defer signal.Stop(reload)

	active := make(map[Mapping]ActiveListener)

	var wg sync.WaitGroup
	limit := make(chan struct{}, 128)

	applyMappings := func(
		mappings []Mapping,
		persistent bool,
	) error {

		next := make(map[Mapping]ActiveListener)
		staged := make(map[Mapping]ActiveListener)

		rollback := func() {
			for _, entry := range staged {
				entry.Listener.Close()
			}
		}

		for _, mapping := range mappings {
			if entry, ok := active[mapping]; ok {
				next[mapping] = entry
				continue
			}

			address := net.JoinHostPort(
				mapping.Bind,
				strconv.Itoa(mapping.Host),
			)

			listener, err := net.Listen("tcp4", address)
			if err != nil {
				rollback()
				return fmt.Errorf(
					"bind %s: %w", address, err,
				)
			}

			entry := ActiveListener{
				Mapping:  mapping,
				Listener: listener,
			}

			staged[mapping] = entry
			next[mapping] = entry
		}

		if persistent {
			if err := persistMappings(path, mappings); err != nil {
				rollback()
				return fmt.Errorf("persist configuration: %w", err)
			}
		}

		for mapping, entry := range active {
			if _, ok := next[mapping]; !ok {
				entry.Listener.Close()

				log.Printf(
					"TCP removed: %s:%d",
					mapping.Bind, mapping.Host,
				)
			}
		}

		for mapping, entry := range staged {
			wg.Add(1)

			go serve(
				ctx,
				entry.Listener,
				mapping,
				limit,
				&wg,
			)

			log.Printf(
				"TCP %s:%d -> %s:%d",
				mapping.Bind, mapping.Host,
				guestIP, mapping.Guest,
			)
		}

		active = next
		return nil
	}

	apply := func() error {
		mappings, err := loadMappings(path)
		if err != nil {
			return err
		}

		return applyMappings(mappings, false)
	}

	if err := apply(); err != nil {
		return err
	}

	requests := make(chan ControlRequest)

	socketPath := controlSocketPath(path)

	control, err := startControl(socketPath, requests)
	if err != nil {
		cancel()
		for _, entry := range active {
			entry.Listener.Close()
		}
		wg.Wait()
		return fmt.Errorf("control socket: %w", err)
	}

	defer control.Close()

	log.Printf("CONTROL_SOCKET_READY: %s", socketPath)
	log.Println("APATCH_NATIVE_PORTD_READY")

	for {
		select {
		case request := <-requests:
			switch strings.Fields(request.Command)[0] {
			case "STATUS":
				ports := make([]Mapping, 0, len(active))

				for mapping := range active {
					ports = append(ports, mapping)
				}

				request.Reply <- ControlResponse{
					OK:      true,
					Message: "RUNNING",
					Ports:   ports,
				}

			case "ADD", "REMOVE":
				current := make([]Mapping, 0, len(active))

				for mapping := range active {
					current = append(current, mapping)
				}

				next, err := mutateMappings(
					request.Command,
					current,
				)

				if err == nil {
					err = applyMappings(next, true)
				}

				if err != nil {
					request.Reply <- ControlResponse{
						OK:      false,
						Message: err.Error(),
					}
				} else {
					request.Reply <- ControlResponse{
						OK:      true,
						Message: "TRANSACTION_OK",
						Ports:   next,
					}
				}

			case "RELOAD":
				err := apply()

				if err != nil {
					request.Reply <- ControlResponse{
						OK:      false,
						Message: err.Error(),
					}
				} else {
					request.Reply <- ControlResponse{
						OK:      true,
						Message: "RELOAD_OK",
					}
				}
			}

		case <-reload:
			log.Println("APATCH_NATIVE_PORTD_RELOADING")

			if err := apply(); err != nil {
				log.Printf(
					"APATCH_NATIVE_PORTD_RELOAD_FAILED: %v",
					err,
				)
			} else {
				log.Println(
					"APATCH_NATIVE_PORTD_RELOAD_OK",
				)
			}

		case <-ctx.Done():
			for _, entry := range active {
				entry.Listener.Close()
			}

			wg.Wait()

			log.Println("APATCH_NATIVE_PORTD_STOPPED")
			return nil
		}
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: apn-portd <ports.conf>")
	}

	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}
