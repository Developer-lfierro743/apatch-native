package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type RuntimeStatus struct {
	CLI           string `json:"cli_version"`
	Module        string `json:"module_version"`
	Kernel        string `json:"kernel"`
	Architecture  string `json:"architecture"`
	SELinux       string `json:"selinux"`
	Supervisor    string `json:"supervisor"`
	SupervisorPID string `json:"supervisor_pid,omitempty"`
	Container     string `json:"container"`
	Network       string `json:"network"`
	PortDaemon    string `json:"port_daemon"`
	PortDaemonPID string `json:"port_daemon_pid,omitempty"`

	MemTotal     uint64 `json:"memory_total_kib"`
	MemAvailable uint64 `json:"memory_available_kib"`
	SwapTotal    uint64 `json:"swap_total_kib"`
	SwapFree     uint64 `json:"swap_free_kib"`
}

func collectStatus() (RuntimeStatus, error) {
	result := RuntimeStatus{
		CLI:          version,
		Module:       "UNKNOWN",
		Kernel:       "UNKNOWN",
		Architecture: "UNKNOWN",
		SELinux:      "UNKNOWN",
		Supervisor:   "UNKNOWN",
		Container:    "UNKNOWN",
		Network:      "UNKNOWN",
		PortDaemon:   "UNKNOWN",
	}

	cmd := exec.Command("su", "-c", `
BASE=/data/adb/apatch-native
CG=/sys/fs/cgroup/apatch-native
MOD=/data/adb/modules/apatch_native

check_pid() {
    NAME="$1"
    FILE="$2"

    if [ ! -r "$FILE" ]; then
        printf '%s=NOT RUNNING\n' "$NAME"
        return
    fi

    PID=$(cat "$FILE")

    case "$PID" in
        ''|*[!0-9]*|0|1)
            printf '%s=INVALID PID\n' "$NAME"
            ;;
        *)
            if kill -0 "$PID" 2>/dev/null; then
                printf '%s=RUNNING\n' "$NAME"
                printf '%s_PID=%s\n' "$NAME" "$PID"
            else
                printf '%s=NOT RUNNING\n' "$NAME"
            fi
            ;;
    esac
}

printf 'MODULE=%s\n' "$(sed -n 's/^version=//p' "$MOD/module.prop" 2>/dev/null)"
printf 'KERNEL=%s\n' "$(uname -r)"
printf 'ARCH=%s\n' "$(uname -m)"
printf 'SELINUX=%s\n' "$(getenforce)"

check_pid SUPERVISOR "$BASE/runtime/supervisor.pid"

if [ ! -d "$CG" ]; then
    echo CONTAINER=STOPPED
elif grep -q '^populated 1$' "$CG/cgroup.events"; then
    echo CONTAINER=ACTIVE
elif grep -q '^populated 0$' "$CG/cgroup.events"; then
    echo CONTAINER=EMPTY
else
    echo CONTAINER=UNKNOWN
fi

if ip link show veth-ubuntu0 >/dev/null 2>&1; then
    echo NETWORK=PRESENT
else
    echo NETWORK=ABSENT
fi

check_pid PORTD "$BASE/runtime/portd.pid"

awk '
    /^(MemTotal|MemAvailable|SwapTotal|SwapFree):/ {
        sub(/:$/, "", $1)
        print $1 "=" $2
    }
' /proc/meminfo
`)

	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		return result, fmt.Errorf("status collection failed: %w", err)
	}

	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		switch key {
		case "MODULE":
			result.Module = value
		case "KERNEL":
			result.Kernel = value
		case "ARCH":
			result.Architecture = value
		case "SELINUX":
			result.SELinux = value
		case "SUPERVISOR":
			result.Supervisor = value
		case "SUPERVISOR_PID":
			result.SupervisorPID = value
		case "CONTAINER":
			result.Container = value
		case "NETWORK":
			result.Network = value
		case "PORTD":
			result.PortDaemon = value
		case "PORTD_PID":
			result.PortDaemonPID = value
		case "MemTotal":
			result.MemTotal, _ = strconv.ParseUint(value, 10, 64)
		case "MemAvailable":
			result.MemAvailable, _ = strconv.ParseUint(value, 10, 64)
		case "SwapTotal":
			result.SwapTotal, _ = strconv.ParseUint(value, 10, 64)
		case "SwapFree":
			result.SwapFree, _ = strconv.ParseUint(value, 10, 64)
		}
	}

	return result, nil
}

func serviceValue(value, pid string) string {
	text := statusValue(value)

	if pid != "" {
		text += paint(dim, " (PID "+pid+")")
	}

	return text
}

func renderStatus(s RuntimeStatus) {
	banner("Native Linux Container Runtime")

	heading("SYSTEM")

	field("CLI version", s.CLI)
	field("Module version", s.Module)
	field("Architecture", s.Architecture)
	field("Kernel", s.Kernel)
	field("Runtime", "Native namespaces")

	heading("SERVICES")

	field("Supervisor",
		serviceValue(s.Supervisor, s.SupervisorPID))

	field("Ubuntu", statusValue(s.Container))
	field("Networking", statusValue(s.Network))

	field("Port Manager",
		serviceValue(s.PortDaemon, s.PortDaemonPID))

	heading("HOST RESOURCES")

	usageBar("RAM", s.MemTotal, s.MemAvailable)
	fmt.Println()
	usageBar("Swap", s.SwapTotal, s.SwapFree)

	heading("SECURITY")

	selinux := s.SELinux

	if selinux == "Enforcing" {
		selinux = paint(green, selinux)
	} else {
		selinux = paint(yellow, selinux)
	}

	field("SELinux", selinux)

	if s.CLI != s.Module {
		fmt.Println()
		warning("CLI and module versions differ")
	}

	fmt.Println()
}

func status() error {
	return statusCommand(nil)
}

func statusCommand(args []string) error {
	asJSON := false

	for _, arg := range args {
		switch arg {
		case "--json":
			asJSON = true
		case "--no-color":
			noColor = true
		default:
			return fmt.Errorf("unknown status option: %s", arg)
		}
	}

	s, err := collectStatus()
	if err != nil {
		return err
	}

	if asJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(s)
	}

	renderStatus(s)
	return nil
}
