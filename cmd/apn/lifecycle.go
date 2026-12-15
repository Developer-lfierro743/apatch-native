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

	banner("Container Lifecycle")
	heading("STARTING UBUNTU")

	p := newProgress(5)
	defer p.clear()

	switch current {
	case "ACTIVE":
		p.complete("Ubuntu already active")

	case "STOPPED":
		if err := run("su", "-c",
			"touch "+state+"/runtime/requests/start"); err != nil {
			return err
		}

		p.complete("Startup request submitted")

	default:
		return fmt.Errorf(
			"unsafe startup state: %s", current)
	}

	if err := p.wait(
		"Container cgroup populated",
		60*time.Second,
		containerActive,
	); err != nil {
		return err
	}

	if err := p.wait(
		"Container networking present",
		30*time.Second,
		containerNetworkReady,
	); err != nil {
		return err
	}

	if err := p.wait(
		"systemd PID 1 detected",
		60*time.Second,
		containerInitReady,
	); err != nil {
		return err
	}

	if err := p.wait(
		"SSH service ready",
		90*time.Second,
		sshReady,
	); err != nil {
		return err
	}

	p.finish("Ubuntu is ready")

	fmt.Println(paint(dim,
		"  Connect using: apn login"))

	return nil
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

	target, err := configuredSSHTarget()
	if err != nil {
		return err
	}

	return run("ssh", "-4", "-p", "22",
		target)
}
