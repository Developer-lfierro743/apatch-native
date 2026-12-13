#!/system/bin/sh
set -eu
umask 077

BASE=/data/adb/apatch-native
RUNTIME="$BASE/runtime"
REQUESTS="$RUNTIME/requests"
MODDIR=/data/adb/modules/apatch_native
TB=/system/bin/toybox
LOCKDIR="$RUNTIME/supervisor.lock.d"

test "$("$TB" id -u)" = 0
mkdir -p "$RUNTIME" "$BASE/logs" "$REQUESTS"
chmod 700 "$RUNTIME" "$BASE/logs" "$REQUESTS"

exec >>"$BASE/logs/supervisor.log" 2>&1

mkdir "$LOCKDIR" 2>/dev/null || exit 1

grep -Eq "^NoNewPrivs:[[:space:]]+0$" /proc/$$/status
grep -Eq "^Seccomp:[[:space:]]+0$" /proc/$$/status
grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status
test "$(getenforce)" = Enforcing

cleanup() {
    rm -f "$RUNTIME/supervisor.pid"
    rmdir "$LOCKDIR" 2>/dev/null || true
    echo APATCH_NATIVE_SUPERVISOR_STOPPED
}

trap cleanup EXIT
trap "exit 0" TERM INT

echo "$$" > "$RUNTIME/supervisor.pid"
echo "=== APATCH-NATIVE SUPERVISOR READY ==="
date

# Uncomment the next line if you want Ubuntu systemd to auto-boot on every phone restart:
# touch "$REQUESTS/start"

while true; do
    if [ -f "$REQUESTS/start" ]; then
        rm -f "$REQUESTS/start"
        echo "APATCH_NATIVE_START_REQUEST_RECEIVED ($(date))"
        /system/bin/sh "$MODDIR/scripts/start-native.sh" &
    fi

    if [ -f "$REQUESTS/stop" ]; then
        rm -f "$REQUESTS/stop"
        echo "APATCH_NATIVE_STOP_REQUEST_RECEIVED ($(date))"
        if [ -d /sys/fs/cgroup/apatch-native ]; then
            find /sys/fs/cgroup/apatch-native -name cgroup.procs -exec cat {} + 2>/dev/null | xargs -r kill -9 2>/dev/null || true
            sleep 1
            find /sys/fs/cgroup/apatch-native -depth -type d -exec rmdir {} \; 2>/dev/null || true
        fi
        rm -rf "$RUNTIME/start.lock.d"
    fi

    sleep 3
done
