package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func portsHelp() {
	banner("Port Manager V2")

	heading("USAGE")
	fmt.Println("  apn ports <command> [arguments]")

	heading("MANAGEMENT")
	field("list", "List published ports")
	field("list --json", "Machine-readable port mappings")
	field("status", "Show port daemon status")
	field("add", "Publish a container port")
	field("remove", "Remove a published port")
	field("reload", "Reload persistent configuration")

	heading("EXAMPLES")
	fmt.Println("  apn ports add 22:2222")
	fmt.Println("  apn ports add 8000:8888 --bind 0.0.0.0")
	fmt.Println("  apn ports remove 8888")

	heading("EXPOSURE")
	field("127.0.0.1", paint(green, "Localhost only"))
	field("0.0.0.0", paint(yellow, "All IPv4 interfaces"))

	fmt.Println()
}

func portsCommand(args []string) error {
	if len(args) == 0 {
		return portsList()
	}

	switch args[0] {
	case "help", "--help", "-h":
		portsHelp()
		return nil

	case "control":
		return portControlCommand(args[1:])

	case "list", "status":
		if len(args) == 2 && args[1] == "--json" {
			return portsJSON()
		}

		if len(args) != 1 {
			return fmt.Errorf(
				"usage: apn ports %s [--json]", args[0],
			)
		}

		if args[0] == "status" {
			return portsStatus()
		}

		return portsList()

	case "add", "remove", "reload":
		return portsManage(args)

	case "edit":
		return fmt.Errorf("live editing not enabled yet")

	default:
		return unknownCommand(args[0], "apn ports", portCommands)
	}
}

func portsList() error {
	return portsSocketStatus(false)
}

func portsStatus() error {
	return portsSocketStatus(true)
}

func portsSocketStatus(verbose bool) error {
	response, err := managedPortRequest("STATUS")
	if err != nil {
		return err
	}

	if !response.OK {
		return fmt.Errorf("%s", response.Message)
	}

	sort.Slice(response.Ports, func(i, j int) bool {
		return response.Ports[i].Host < response.Ports[j].Host
	})

	banner("Port Manager V2")

	if verbose {
		heading("DAEMON")
		field("Status", statusValue("RUNNING"))
		field("PID", fmt.Sprint(response.PID))
		field("Published ports", fmt.Sprint(len(response.Ports)))
	}

	heading("PUBLISHED PORTS")
	fmt.Println()

	if len(response.Ports) == 0 {
		fmt.Println(paint(dim, "  No published ports"))
		return nil
	}

	compact := compactLayout()

	if !compact {
		fmt.Println(paint(bold, fmt.Sprintf(
			"  %-6s %-22s %-22s %s",
			"PROTO", "UBUNTU GUEST", "ANDROID HOST", "EXPOSURE",
		)))
	}

	external := 0

	for _, mapping := range response.Ports {
		exposure := paint(yellow, "INTERFACE")

		switch mapping.Bind {
		case "127.0.0.1":
			exposure = paint(green, "LOCAL")
		case "0.0.0.0":
			exposure = paint(yellow, "EXTERNAL")
			external++
		}

		if compact {
			fmt.Printf("  TCP %d:%d  %s\n",
				mapping.Guest,
				mapping.Host,
				exposure,
			)

			fmt.Printf("    Guest: 10.200.1.2:%d\n",
				mapping.Guest)

			fmt.Printf("    Host:  %s:%d\n",
				mapping.Bind, mapping.Host)

			fmt.Println()
		} else {
			fmt.Printf("  %-6s %-22s %-22s %s\n",
				"TCP",
				fmt.Sprintf("10.200.1.2:%d", mapping.Guest),
				fmt.Sprintf("%s:%d", mapping.Bind, mapping.Host),
				exposure,
			)
		}
	}

	if external > 0 {
		fmt.Println()
		warning(fmt.Sprintf(
			"%d port(s) bound to all IPv4 interfaces.",
			external,
		))
	}

	fmt.Println()
	return nil
}

func portsJSON() error {
	response, err := managedPortRequest("STATUS")
	if err != nil {
		return err
	}

	if !response.OK {
		return fmt.Errorf("%s", response.Message)
	}

	type publishedPort struct {
		Protocol  string `json:"protocol"`
		GuestIP   string `json:"guest_ip"`
		GuestPort int    `json:"guest_port"`
		HostPort  int    `json:"host_port"`
		Bind      string `json:"bind"`
		Exposure  string `json:"exposure"`
	}

	mappings := make([]publishedPort, 0, len(response.Ports))

	sort.Slice(response.Ports, func(i, j int) bool {
		return response.Ports[i].Host < response.Ports[j].Host
	})

	for _, mapping := range response.Ports {
		exposure := "interface"

		switch mapping.Bind {
		case "127.0.0.1":
			exposure = "local"
		case "0.0.0.0":
			exposure = "external"
		}

		mappings = append(mappings, publishedPort{
			Protocol:  "tcp",
			GuestIP:   "10.200.1.2",
			GuestPort: mapping.Guest,
			HostPort:  mapping.Host,
			Bind:      mapping.Bind,
			Exposure:  exposure,
		})
	}

	result := struct {
		PID   int             `json:"pid"`
		Count int             `json:"count"`
		Ports []publishedPort `json:"ports"`
	}{
		PID:   response.PID,
		Count: len(mappings),
		Ports: mappings,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(result)
}
