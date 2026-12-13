#!/system/bin/sh
set -eu
umask 077

MODDIR=${0%/*}
STATE=/data/adb/apatch-native
TB=/system/bin/toybox

[ "$("$TB" id -u)" = 0 ] || exit 1

mkdir -p "$STATE/logs"
chmod 700 "$STATE" "$STATE/logs"

exec >>"$STATE/logs/service.log" 2>&1

echo "=== APATCH-NATIVE SERVICE ==="
date
uname -r

echo "=== SECURITY CONTEXT ==="
grep -E '^(NoNewPrivs|Seccomp|Seccomp_filters):' \
    /proc/$$/status

grep -Eq '^Seccomp_filters:[[:space:]]+0$' \
    /proc/$$/status || {
    echo APATCH_NATIVE_INHERITED_FILTER_REJECTED
    exit 1
}

echo APATCH_NATIVE_CLEAN_CONTEXT_OK
echo APATCH_NATIVE_SERVICE_READY

echo APATCH_NATIVE_SUPERVISOR_STARTING

"$TB" sh "$MODDIR/scripts/supervisor.sh" \
    </dev/null >/dev/null 2>&1 &
