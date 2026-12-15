package main

import (
	"fmt"
	"strings"
	"time"
)

func stop() error {
	current, err := containerState()
	if err != nil {
		return err
	}

	banner("Container Lifecycle")
	heading("STOPPING UBUNTU")

	if current == "STOPPED" {
		success("Ubuntu already stopped")
		return nil
	}

	if current != "ACTIVE" {
		return fmt.Errorf(
			"unsafe shutdown state: %s", current)
	}

	p := newProgress(2)
	defer p.clear()

	if err := run("su", "-c",
		"touch "+state+"/runtime/requests/stop"); err != nil {
		return err
	}

	p.complete("Graceful shutdown requested")

	if err := p.wait(
		"Container stopped",
		120*time.Second,
		func() bool {
			return rootCheck(
				"test ! -d /sys/fs/cgroup/apatch-native")
		},
	); err != nil {
		return err
	}

	p.finish("Ubuntu stopped safely")

	return nil
}

func restart() error {
	if err := stop(); err != nil {
		return err
	}
	if err := lifecycleContext.Err(); err != nil {
		return err
	}
	return start()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

func execute(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: apn exec <command> [arguments]")
	}

	current, err := containerState()
	if err != nil {
		return err
	}

	if current != "ACTIVE" {
		return fmt.Errorf("Ubuntu is not active; use apn start")
	}

	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}

	target, err := configuredSSHTarget()
	if err != nil {
		return err
	}

	return run("ssh", "-4", "-p", "22",
		target,
		strings.Join(quoted, " "))
}

func stats() error {
	return run("su", "-c", `
echo "=== Host Memory ==="
grep -E '^(MemTotal|MemAvailable|SwapTotal|SwapFree):' /proc/meminfo

echo
echo "=== Host Load ==="
cat /proc/loadavg

echo
echo "=== Container Cgroup ==="
CG=/sys/fs/cgroup/apatch-native

if [ -d "$CG" ]; then
    cat "$CG/cgroup.events"
    echo "Available controllers:"
    cat "$CG/cgroup.controllers"
else
    echo STOPPED
fi
`)
}

func ports() error {
	return run("su", "-c", `
APN_PORTS_CONFIG=/data/adb/apatch-native/config/ports.conf
. /data/adb/modules/apatch_native/scripts/ports.sh

echo "=== Configured TCP Forwarding ==="
apn_ports_list
`)
}
