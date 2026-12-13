#!/system/bin/sh
set -eu
umask 077

BASE=/data/adb/apatch-native
RUNTIME="$BASE/runtime"
TB=/system/bin/toybox

test "$("$TB" id -u)" = 0

mkdir -p "$RUNTIME" "$BASE/logs"
chmod 700 "$RUNTIME" "$BASE/logs"

exec >>"$BASE/logs/supervisor.log" 2>&1

exec 9>"$RUNTIME/supervisor.lock"
"$TB" flock -n 9 || exit 1

grep -Eq '^NoNewPrivs:[[:space:]]+0$' /proc/$$/status
grep -Eq '^Seccomp:[[:space:]]+0$' /proc/$$/status
grep -Eq '^Seccomp_filters:[[:space:]]+0$' /proc/$$/status

test "$(getenforce)" = Enforcing

cleanup() {
    rm -f "$RUNTIME/supervisor.pid"
    echo APATCH_NATIVE_SUPERVISOR_STOPPED
}

trap cleanup EXIT
trap 'exit 0' TERM INT

echo "$$" > "$RUNTIME/supervisor.pid"

echo "=== APATCH-NATIVE SUPERVISOR ==="
date

echo APATCH_NATIVE_SUPERVISOR_READY

while true; do
    sleep 5
done
