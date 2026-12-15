package main

import "fmt"

func logsCommand(args []string) error {
	follow := false

	for _, arg := range args {
		switch arg {
		case "--follow", "-f":
			follow = true
		default:
			return fmt.Errorf("unknown logs option: %s", arg)
		}
	}

	command := "tail -n 25 "

	if follow {
		command = "tail -n 25 -f "
	}

	return run("su", "-c",
		command+state+"/logs/ubuntu.log")
}
