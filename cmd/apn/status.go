package main

func status() error {
	return run("su", "-c", `
BASE=/data/adb/apatch-native
CG=/sys/fs/cgroup/apatch-native

echo "=== APatch-Native Status ==="
echo

echo "CLI: 0.1.0-dev.4"

if [ -r /data/adb/modules/apatch_native/module.prop ]; then
    grep '^version=' /data/adb/modules/apatch_native/module.prop
fi

echo "Kernel: $(uname -r)"
echo "Architecture: $(uname -m)"

if [ -r "$BASE/runtime/supervisor.pid" ]; then
    PID=$(cat "$BASE/runtime/supervisor.pid")
    case "$PID" in
        ''|*[!0-9]*|0|1)
            echo "Supervisor: INVALID PID"
            ;;
        *)
            if kill -0 "$PID" 2>/dev/null; then
                echo "Supervisor: PID $PID present"
            else
                echo "Supervisor: NOT RUNNING"
            fi
            ;;
    esac
else
    echo "Supervisor: NOT RUNNING"
fi

if [ ! -d "$CG" ]; then
    echo "Container: STOPPED"
elif [ ! -r "$CG/cgroup.events" ]; then
    echo "Container: UNKNOWN"
elif grep -q '^populated 1$' "$CG/cgroup.events"; then
    echo "Container: ACTIVE"
elif grep -q '^populated 0$' "$CG/cgroup.events"; then
    echo "Container: EMPTY"
else
    echo "Container: UNKNOWN"
fi

if ip link show veth-ubuntu0 >/dev/null 2>&1; then
    echo "Network interface: PRESENT"
else
    echo "Network interface: ABSENT"
fi

echo
echo "=== Host Memory ==="
grep -E '^(MemTotal|MemAvailable|SwapTotal|SwapFree):' /proc/meminfo
`)
}
