package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const socketPath = "/data/adb/apatch-native/runtime/portd.sock"

func main() {
	if os.Geteuid() != 0 {
		fmt.Fprintln(os.Stderr, "apn-portctl: root required")
		os.Exit(1)
	}

	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "missing control command")
		os.Exit(1)
	}

	valid := false

	switch args[0] {
	case "PING", "STATUS", "RELOAD":
		valid = len(args) == 1

	case "ADD":
		valid = len(args) == 2 || len(args) == 3

	case "REMOVE":
		valid = len(args) == 2
	}

	if !valid {
		fmt.Fprintln(os.Stderr, "invalid control command")
		os.Exit(1)
	}

	for _, arg := range args {
		if strings.ContainsAny(arg, "\r\n\x00") {
			fmt.Fprintln(os.Stderr, "invalid command argument")
			os.Exit(1)
		}
	}

	response, err := portRequest(
		socketPath,
		strings.Join(args, " "),
	)

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := json.NewEncoder(os.Stdout).Encode(response); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
