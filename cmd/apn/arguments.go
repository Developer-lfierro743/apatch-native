package main

import (
	"fmt"
	"strings"
)

type UsageError struct {
	Message string
}

func (e *UsageError) Error() string {
	return e.Message
}

func validateArguments(args []string) error {
	if len(args) == 0 {
		return nil
	}

	switch args[0] {
	case "start", "stop", "exit", "restart",
		"login", "doctor", "version",
		"--version", "-v", "help", "--help", "-h":

		if len(args) != 1 {
			return &UsageError{
				Message: fmt.Sprintf(
					"unexpected arguments: %s\nUsage: apn %s",
					strings.Join(args[1:], " "),
					args[0],
				),
			}
		}
	}

	return nil
}

func contextualHelp(args []string) bool {
	if len(args) != 2 {
		return false
	}

	if args[1] != "--help" && args[1] != "-h" {
		return false
	}

	switch args[0] {
	case "start":
		fmt.Println("Usage: apn start")
		fmt.Println("Start Ubuntu and wait for readiness.")

	case "stop", "exit":
		fmt.Println("Usage: apn " + args[0])
		fmt.Println("Gracefully shut down Ubuntu.")

	case "restart":
		fmt.Println("Usage: apn restart")
		fmt.Println("Gracefully stop and restart Ubuntu.")

	case "login":
		fmt.Println("Usage: apn login")
		fmt.Println("Connect to Ubuntu through SSH.")

	case "doctor":
		fmt.Println("Usage: apn doctor")
		fmt.Println("Run runtime and security diagnostics.")

	case "status", "info":
		fmt.Println("Usage: apn " + args[0] + " [--json]")

	case "stats":
		fmt.Println("Usage: apn stats [--live] [--json]")
		fmt.Println("       apn stats --live --interval SECONDS")

	case "logs":
		fmt.Println("Usage: apn logs [--follow|-f]")

	case "completion":
		fmt.Println("Usage: apn completion bash|zsh")

	default:
		return false
	}

	return true
}
