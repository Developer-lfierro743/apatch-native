package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

const productionPortSocket = "/data/adb/apatch-native/runtime/portd.sock"

func managementPort(value string) (int, error) {
	port, err := strconv.Atoi(value)

	if err != nil || port < 1 || port > 65535 ||
		strconv.Itoa(port) != value {
		return 0, fmt.Errorf("invalid port: %q", value)
	}

	return port, nil
}

func portsManage(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing management command")
	}

	var command string

	switch args[0] {
	case "add":
		if len(args) != 2 && len(args) != 4 {
			return fmt.Errorf(
				"usage: ports add GUEST:HOST [--bind IPv4]",
			)
		}

		parts := strings.Split(args[1], ":")

		if len(parts) != 2 {
			return fmt.Errorf("expected GUEST:HOST")
		}

		guest, err := managementPort(parts[0])
		if err != nil {
			return err
		}

		host, err := managementPort(parts[1])
		if err != nil {
			return err
		}

		bind := "127.0.0.1"

		if len(args) == 4 {
			if args[2] != "--bind" {
				return fmt.Errorf("expected --bind")
			}

			ip := net.ParseIP(args[3])

			if ip == nil || ip.To4() == nil {
				return fmt.Errorf("invalid IPv4 bind address")
			}

			bind = ip.To4().String()
		}

		command = fmt.Sprintf(
			"ADD %d:%d %s", guest, host, bind,
		)

	case "remove":
		if len(args) != 2 {
			return fmt.Errorf("usage: ports remove HOST")
		}

		host, err := managementPort(args[1])
		if err != nil {
			return err
		}

		command = fmt.Sprintf("REMOVE %d", host)

	case "reload":
		if len(args) != 1 {
			return fmt.Errorf("usage: ports reload")
		}

		command = "RELOAD"

	default:
		return fmt.Errorf("unsupported management command")
	}

	response, err := managedPortRequest(command)
	if err != nil {
		return err
	}

	if !response.OK {
		return fmt.Errorf(
			"daemon rejected request: %s",
			response.Message,
		)
	}

	fmt.Println(response.Message)

	return nil
}
