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

REQUESTS="$RUNTIME/requests"
MODDIR=/data/adb/modules/apatch_native

mkdir -p "$REQUESTS"
chmod 700 "$REQUESTS"

while true; do
    if [ -f "$REQUESTS/start" ]; then
        rm -f "$REQUESTS/start"
        echo APATCH_NATIVE_START_REQUEST_RECEIVED

        /system/bin/sh "$MODDIR/scripts/start-native.sh" 9>&- &
    fi

    sleep 5
done
