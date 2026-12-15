package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type SystemInfo struct {
	Device     map[string]string `json:"device"`
	Runtime    map[string]string `json:"runtime"`
	Container  map[string]string `json:"container"`
	Kernel     map[string]string `json:"kernel"`
	Storage    map[string]string `json:"storage"`
	Networking map[string]string `json:"networking"`
	Security   map[string]string `json:"security"`
}

func collectInfo() (SystemInfo, error) {
	info := SystemInfo{
		Device:     make(map[string]string),
		Runtime:    make(map[string]string),
		Container:  make(map[string]string),
		Kernel:     make(map[string]string),
		Storage:    make(map[string]string),
		Networking: make(map[string]string),
		Security:   make(map[string]string),
	}

	cmd := exec.Command("su", "-c", `
BASE=/data/adb/apatch-native
CONF="$BASE/config/native.conf"
CG=/sys/fs/cgroup/apatch-native

emit() {
    printf "%s.%s=%s\n" "$1" "$2" "$3"
}

config() {
    sed -n "s/^$1=//p" "$CONF" | head -n 1
}

ROOTFS=$(config ROOTFS)

emit device manufacturer "$(getprop ro.product.manufacturer)"
emit device model "$(getprop ro.product.model)"
emit device codename "$(getprop ro.product.device)"
emit device android "$(getprop ro.build.version.release)"
emit device api "$(getprop ro.build.version.sdk)"
emit device soc "$(getprop ro.soc.model)"
emit device abi "$(getprop ro.product.cpu.abi)"
emit device online_cpus "$(cat /sys/devices/system/cpu/online)"

emit runtime module_version "$(sed -n 's/^version=//p' /data/adb/modules/apatch_native/module.prop)"
emit runtime autostart "$(config AUTOSTART)"
emit runtime schema "$(config SCHEMA)"

emit kernel release "$(uname -r)"
emit kernel architecture "$(uname -m)"

for ns in pid mnt net ipc uts user cgroup time; do
    if [ -L "/proc/self/ns/$ns" ]; then
        emit kernel "namespace_$ns" "Present"
    else
        emit kernel "namespace_$ns" "Unavailable"
    fi
done

V1=0
V2=0

grep -q " - cgroup " /proc/self/mountinfo && V1=1
grep -q " - cgroup2 " /proc/self/mountinfo && V2=1

case "$V1:$V2" in
    1:1) HIERARCHY=Hybrid ;;
    0:1) HIERARCHY=v2 ;;
    1:0) HIERARCHY=v1 ;;
    *) HIERARCHY=Unavailable ;;
esac

emit kernel cgroup_hierarchy "$HIERARCHY"
emit kernel supported_controllers "$(awk 'NR>1 && $4==1 {printf "%s ",$1}' /proc/cgroups)"
emit kernel host_v2_controllers "$(cat /sys/fs/cgroup/cgroup.controllers 2>/dev/null)"
emit kernel container_controllers "$(cat "$CG/cgroup.controllers" 2>/dev/null)"

emit container rootfs "$ROOTFS"
emit container hostname "$(config HOSTNAME)"

if [ -n "$ROOTFS" ] && [ -d "$ROOTFS" ]; then
    DISTRO=$(sed -n "s/^PRETTY_NAME=//p" "$ROOTFS/etc/os-release" 2>/dev/null | head -n 1 | tr -d "\"")

    emit container distribution "$DISTRO"
    emit container init_executable "$(readlink "$ROOTFS/sbin/init" 2>/dev/null)"
    emit storage filesystem "$(stat -f -c "%T" "$ROOTFS" 2>/dev/null)"

    df -k "$ROOTFS" | awk 'NR==2 {
        printf "storage.total_kib=%s\n",$2
        printf "storage.used_kib=%s\n",$3
        printf "storage.available_kib=%s\n",$4
        printf "storage.usage=%s\n",$5
    }'
fi

if [ ! -d "$CG" ]; then
    emit container state STOPPED
elif grep -q "^populated 1$" "$CG/cgroup.events"; then
    emit container state ACTIVE
elif grep -q "^populated 0$" "$CG/cgroup.events"; then
    emit container state EMPTY
else
    emit container state UNKNOWN
fi

if [ -r "$CG/init.scope/cgroup.procs" ]; then
    for pid in $(cat "$CG/init.scope/cgroup.procs"); do
        case "$pid" in
            ""|*[!0-9]*) continue ;;
        esac

        NSPID=$(awk '/^NSpid:/ {print $NF}' "/proc/$pid/status" 2>/dev/null)

        if [ "$NSPID" = "1" ]; then
            emit container init_process "$(cat "/proc/$pid/comm" 2>/dev/null)"
            emit container init_host_pid "$pid"
            emit container init_namespace_pid "$NSPID"
            break
        fi
    done
fi

emit networking mode "$(config NETWORK)"

if ip link show veth-ubuntu0 >/dev/null 2>&1; then
    emit networking interface veth-ubuntu0
    emit networking host_address "$(ip -4 addr show veth-ubuntu0 | awk '/inet / {print $2; exit}')"
fi

emit security selinux "$(getenforce)"
emit security effective_capabilities "$(awk '/^CapEff:/ {print $2}' /proc/self/status)"

if [ -S "$BASE/runtime/portd.sock" ]; then
    emit security port_control "Unix socket present"
else
    emit security port_control "Unavailable"
fi

exit 0
`)

	output, err := cmd.Output()
	if err != nil {
		return info, fmt.Errorf("system information collection failed: %w", err)
	}

	groups := map[string]map[string]string{
		"device":     info.Device,
		"runtime":    info.Runtime,
		"container":  info.Container,
		"kernel":     info.Kernel,
		"storage":    info.Storage,
		"networking": info.Networking,
		"security":   info.Security,
	}

	for _, line := range strings.Split(string(output), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		group, name, ok := strings.Cut(key, ".")
		if !ok {
			continue
		}

		if target, exists := groups[group]; exists {
			target[name] = strings.TrimSpace(value)
		}
	}

	info.Runtime["cli_version"] = version
	info.Runtime["backend"] = "Native namespaces"
	info.Runtime["virtualization"] = "None"

	if response, err := managedPortRequest("STATUS"); err == nil && response.OK {
		info.Networking["published_ports"] = fmt.Sprint(len(response.Ports))
		info.Networking["port_manager"] = "RUNNING"

		if len(response.Ports) > 0 {
			info.Networking["guest_address"] = "10.200.1.2"
		}
	}

	return info, nil
}

func infoValue(values map[string]string, key string) string {
	if value := values[key]; value != "" {
		return value
	}
	return "Unavailable"
}

func renderInfo(info SystemInfo) {
	banner("System Information")

	heading("DEVICE")
	field("Manufacturer", infoValue(info.Device, "manufacturer"))
	field("Model", infoValue(info.Device, "model"))
	field("Codename", infoValue(info.Device, "codename"))
	field("Android", infoValue(info.Device, "android"))
	field("API level", infoValue(info.Device, "api"))
	field("SoC", infoValue(info.Device, "soc"))
	field("ABI", infoValue(info.Device, "abi"))
	field("Online CPUs", infoValue(info.Device, "online_cpus"))

	heading("RUNTIME")
	field("CLI version", version)
	field("Module version", infoValue(info.Runtime, "module_version"))
	field("Backend", info.Runtime["backend"])
	field("Virtualization", info.Runtime["virtualization"])
	field("Config schema", infoValue(info.Runtime, "schema"))

	autostart := infoValue(info.Runtime, "autostart")
	switch autostart {
	case "0":
		autostart = "Disabled"
	case "1":
		autostart = "Enabled"
	}
	field("Autostart", autostart)

	heading("CONTAINER")
	field("Distribution", infoValue(info.Container, "distribution"))
	field("State", statusValue(infoValue(info.Container, "state")))
	field("Root filesystem", infoValue(info.Container, "rootfs"))
	field("Init executable", infoValue(info.Container, "init_executable"))
	field("Init process", infoValue(info.Container, "init_process"))
	field("Init host PID", infoValue(info.Container, "init_host_pid"))
	field("Init namespace PID", infoValue(info.Container, "init_namespace_pid"))

	heading("KERNEL")
	field("Release", infoValue(info.Kernel, "release"))
	field("Architecture", infoValue(info.Kernel, "architecture"))
	field("Cgroup hierarchy", infoValue(info.Kernel, "cgroup_hierarchy"))

	heading("NAMESPACES")
	for _, ns := range []string{
		"pid", "mnt", "net", "ipc",
		"uts", "user", "cgroup", "time",
	} {
		value := infoValue(info.Kernel, "namespace_"+ns)

		if value == "Present" {
			value = paint(green, value)
		}

		field(ns, value)
	}

	heading("CGROUP CONTROLLERS")
	field("Kernel supported", infoValue(info.Kernel, "supported_controllers"))
	field("Host v2 available", infoValue(info.Kernel, "host_v2_controllers"))

	controllers := info.Kernel["container_controllers"]
	if controllers == "" {
		controllers = "None reported"
	}
	field("Container available", controllers)

	heading("STORAGE")
	field("Filesystem", infoValue(info.Storage, "filesystem"))
	field("Total (KiB)", infoValue(info.Storage, "total_kib"))
	field("Used (KiB)", infoValue(info.Storage, "used_kib"))
	field("Available (KiB)", infoValue(info.Storage, "available_kib"))
	field("Utilization", infoValue(info.Storage, "usage"))

	heading("NETWORKING")
	field("Mode", infoValue(info.Networking, "mode"))
	field("Interface", infoValue(info.Networking, "interface"))
	field("Host address", infoValue(info.Networking, "host_address"))
	field("Guest address", infoValue(info.Networking, "guest_address"))
	field("Published ports", infoValue(info.Networking, "published_ports"))

	heading("SECURITY")
	field("SELinux", infoValue(info.Security, "selinux"))
	field("Port control", infoValue(info.Security, "port_control"))
	field("Root capabilities", infoValue(info.Security, "effective_capabilities"))

	fmt.Println()

	if info.Runtime["module_version"] != version {
		warning("CLI and module versions differ")
	}
}

func infoCommand(args []string) error {
	jsonOutput := false

	if len(args) == 1 && args[0] == "--json" {
		jsonOutput = true
	} else if len(args) != 0 {
		return fmt.Errorf("usage: apn info [--json]")
	}

	info, err := collectInfo()
	if err != nil {
		return err
	}

	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(info)
	}

	renderInfo(info)
	return nil
}
