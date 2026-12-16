package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

const (
	version = "0.1.0-dev.13"
	state   = "/data/adb/apatch-native"
)

func help() {
	banner("Native Linux Container Runtime")

	heading("USAGE")
	fmt.Println("  apn [--no-color] <command> [arguments]")

	heading("CONTAINER")
	field("start", "Start native Ubuntu")
	field("stop / exit", "Gracefully stop Ubuntu")
	field("restart", "Restart Ubuntu")
	field("login", "Enter Ubuntu via SSH")
	field("exec", "Execute a command in Ubuntu")

	heading("MANAGEMENT")
	field("ports", "Manage published ports")
	field("status", "Show runtime dashboard")
	field("stats", "Show resource usage")
	field("stats --live", "Live resource monitor")
	field("stats --json", "Machine-readable metrics")
	field("doctor", "Run system diagnostics")
	field("info", "Show system information")
	field("info --json", "Machine-readable system information")
	field("logs", "Show container logs")
	field("logs --follow", "Follow live container logs")

	heading("OPTIONS")
	field("status --json", "Machine-readable status")
	field("--no-color", "Disable terminal colors")
	field("version", "Show CLI version")
	field("help", "Show this help")
	field("completion", "Generate shell autocomplete")

	fmt.Println()
	fmt.Println(paint(dim, "Native Linux. No UML. No virtualization."))
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func dispatch(args []string) error {
	if len(args) == 0 {
		help()
		return nil
	}

	switch args[0] {
	case "help", "--help", "-h":
		help()

	case "version", "--version", "-v":
		fmt.Println("APatch-Native CLI " + version)

	case "status":
		return statusCommand(args[1:])

	case "logs":
		return logsCommand(args[1:])

	case "start":
		return lifecycleCommand(start)

	case "login":
		return login()

	case "exit", "stop":
		return lifecycleCommand(stop)

	case "restart":
		return lifecycleCommand(restart)

	case "exec":
		return execute(args[1:])

	case "__complete-ports":
		if len(args) != 1 {
			return fmt.Errorf("invalid completion request")
		}
		return completePublishedPorts()

	case "completion":
		return completionCommand(args[1:])

	case "info":
		return infoCommand(args[1:])

	case "doctor":
		return doctor()

	case "stats":
		return statsCommand(args[1:])

	case "ports":
		return portsCommand(args[1:])

	default:
		return unknownCommand(args[0], "apn", mainCommands)
	}

	return nil
}

func main() {
	args := os.Args[1:]

	for len(args) > 0 && args[0] == "--no-color" {
		noColor = true
		args = args[1:]
	}

	if contextualHelp(args) {
		return
	}

	if err := validateArguments(args); err != nil {
		renderError(err)
		os.Exit(2)
	}

	if err := dispatch(args); err != nil {
		renderError(err)

		if lifecycleCancelled(err) {
			os.Exit(130)
		}

		var usage *UsageError
		if errors.As(err, &usage) {
			os.Exit(2)
		}

		os.Exit(1)
	}
}
