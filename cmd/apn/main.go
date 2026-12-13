package main

import (
	"fmt"
	"os"
	"os/exec"
)

const (
	version = "0.1.0-dev.4"
	state   = "/data/adb/apatch-native"
)

func help() {
	fmt.Println(`APatch-Native CLI ` + version + `

Usage:
  apn <command> [arguments]

Commands:
  start       Start native Ubuntu
  login       Enter Ubuntu via SSH
  exit        Gracefully shut down Ubuntu
  stop        Alias for exit
  restart     Restart Ubuntu
  status      Show container status
  exec        Execute a command in Ubuntu
  logs        Show container logs
  stats       Show resource usage
  ports       Show port forwarding
  version     Show CLI version
  help        Show this help

Native Linux on Android.
No UML. No virtualization.`)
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
		return status()

	case "logs":
		return run("su", "-c",
			"tail -n 25 "+state+"/logs/ubuntu.log")

	case "start":
		return start()

	case "login":
		return login()

	case "exit", "stop",
		"restart", "exec", "stats", "ports":
		return fmt.Errorf(
			"%s: implementation pending", args[0])

	default:
		return fmt.Errorf(
			"unknown command %q; use apn help", args[0])
	}

	return nil
}

func main() {
	if err := dispatch(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "apn:", err)
		os.Exit(1)
	}
}
