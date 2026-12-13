package main

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

const sshAddress = "10.200.1.2:22"

func containerState() (string, error) {
	out, err := exec.Command("su", "-c", `
CG=/sys/fs/cgroup/apatch-native
if [ ! -d "$CG" ]; then
    echo STOPPED
elif grep -q '^populated 1$' "$CG/cgroup.events"; then
    echo ACTIVE
elif grep -q '^populated 0$' "$CG/cgroup.events"; then
    echo EMPTY
else
    echo UNKNOWN
fi
`).Output()

	return strings.TrimSpace(string(out)), err
}

func sshReady() bool {
	conn, err := net.DialTimeout(
		"tcp", sshAddress, 2*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	return err == nil &&
		strings.HasPrefix(string(buf[:n]), "SSH-")
}

func start() error {
	current, err := containerState()
	if err != nil {
		return err
	}

	switch current {
	case "ACTIVE":
		fmt.Println("Ubuntu already active.")
	case "STOPPED":
		fmt.Println("Starting native Ubuntu...")
		if err := run("su", "-c",
			"touch "+state+"/runtime/requests/start"); err != nil {
			return err
		}
	default:
		return fmt.Errorf(
			"unsafe startup state: %s", current)
	}

	fmt.Println("Waiting for SSH readiness...")

	deadline := time.Now().Add(90 * time.Second)

	for time.Now().Before(deadline) {
		if sshReady() {
			fmt.Println("Ubuntu SSH is ready.")
			fmt.Println("Use: apn login")
			return nil
		}
		time.Sleep(2 * time.Second)
	}

	return fmt.Errorf(
		"SSH readiness timed out; check apn status and apn logs")
}

func login() error {
	current, err := containerState()
	if err != nil {
		return err
	}
	if current != "ACTIVE" {
		return fmt.Errorf(
			"Ubuntu is not active; use apn start")
	}

	return run("ssh", "-4", "-p", "22",
		"developer-lfierro743@10.200.1.2")
}
