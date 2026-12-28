#!/system/bin/sh
set -eu
umask 077

MODDIR=${0%/*}
STATE=/data/adb/apatch-native
TB=/system/bin/toybox
SH=/system/bin/sh

[ "$("$TB" id -u)" = 0 ] || exit 1

mkdir -p "$STATE/logs" "$STATE/runtime/requests"
chmod 700 "$STATE" "$STATE/logs" "$STATE/runtime" "$STATE/runtime/requests"

mkdir -p "$STATE/config"
chmod 700 "$STATE/config"
# Initialize missing configuration without replacing existing settings.
for name in native devices storage ports resources; do
    CONF="$STATE/config/$name.conf"

    if [ -L "$CONF" ]; then
        echo "APN_CONFIG_SYMLINK_REJECTED: $name" >&2
        exit 1
    fi

    if [ ! -e "$CONF" ]; then
        cp "$MODDIR/config/$name.conf" "$CONF"
    fi

    [ -f "$CONF" ] || exit 1

    chown 0:0 "$CONF"
    chmod 600 "$CONF"
done

exec >>"$STATE/logs/service.log" 2>&1

echo "=== APATCH-NATIVE SERVICE ==="
date
uname -r

grep -E "^(NoNewPrivs|Seccomp|Seccomp_filters):" /proc/$$/status
grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status || {
    echo APATCH_NATIVE_INHERITED_FILTER_REJECTED
    exit 1
}

# Runtime locks belong to a specific Android boot.
RUNTIME="$STATE/runtime"
BOOT_FILE="$RUNTIME/boot-id"
BOOT_LOCK="$RUNTIME/boot-recovery.lock"

if [ -L "$BOOT_LOCK" ]; then
    echo APN_BOOT_LOCK_SYMLINK_REJECTED
    exit 1
fi

exec 9>>"$BOOT_LOCK"

if ! "$TB" flock -xn 8 8>&9; then
    echo APN_BOOT_RECOVERY_ALREADY_RUNNING
    exit 1
fi

echo APN_BOOT_RECOVERY_LOCK_ACQUIRED

CURRENT_BOOT=$(cat /proc/sys/kernel/random/boot_id)

valid_boot_id() {
    printf '%s\n' "$1" | grep -Eq '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
}

valid_boot_id "$CURRENT_BOOT" || exit 1

if [ -L "$BOOT_FILE" ]; then
    echo APN_BOOT_ID_SYMLINK_REJECTED
    exit 1
fi

if [ -e "$BOOT_FILE" ]; then
    [ -f "$BOOT_FILE" ] || exit 1

    PREVIOUS_BOOT=$(cat "$BOOT_FILE")
    valid_boot_id "$PREVIOUS_BOOT" || exit 1

    if [ "$PREVIOUS_BOOT" != "$CURRENT_BOOT" ]; then
        echo APN_NEW_HOST_BOOT_DETECTED

        for name in supervisor.lock.d start.lock.d; do
            if [ -e "$RUNTIME/$name" ] || [ -L "$RUNTIME/$name" ]; then
                [ ! -L "$RUNTIME/$name" ] || exit 1
                rmdir "$RUNTIME/$name" || exit 1
            fi
        done

        rm -f "$RUNTIME/supervisor.pid" "$RUNTIME/portd.pid"
        rm -f "$RUNTIME/requests/start" "$RUNTIME/requests/stop"

        echo APN_STALE_BOOT_LOCKS_RECONCILED
    else
        echo APN_SAME_HOST_BOOT_DETECTED
    fi
else
    for name in supervisor.lock.d start.lock.d supervisor.pid portd.pid; do
        if [ -e "$RUNTIME/$name" ] || [ -L "$RUNTIME/$name" ]; then
            echo APN_UNKNOWN_BOOT_REQUIRES_RECONCILIATION
            exit 1
        fi
    done
fi

if [ -e "$RUNTIME/supervisor.lock.d" ]; then
    echo APN_SUPERVISOR_LOCK_PRESERVED
    exit 1
fi

BOOT_TMP=$(mktemp "$RUNTIME/boot-id.XXXXXXXX")
printf '%s\n' "$CURRENT_BOOT" > "$BOOT_TMP"
chmod 600 "$BOOT_TMP"
mv -f "$BOOT_TMP" "$BOOT_FILE"

"$MODDIR/bin/apn-cgroup" reconcile-boot || {
    echo APN_RESOURCE_BOOT_RECOVERY_FAILED
    exit 1
}

echo APN_RESOURCE_BOOT_RECOVERY_COMPLETE
echo APN_BOOT_IDENTITY_VERIFIED

echo APATCH_NATIVE_CLEAN_CONTEXT_OK
echo APATCH_NATIVE_SUPERVISOR_STARTING

"$SH" "$MODDIR/scripts/supervisor.sh" 9>&- </dev/null >/dev/null 2>&1 &

ATTEMPTS=0

while [ ! -d "$RUNTIME/supervisor.lock.d" ]; do
    if [ "$ATTEMPTS" -ge 10 ]; then
        echo APN_SUPERVISOR_START_TIMEOUT
        exit 1
    fi

    ATTEMPTS=$((ATTEMPTS + 1))
    sleep 1
done

echo APN_SUPERVISOR_LOCK_OBSERVED

"$TB" flock -u 8 8>&9
exec 9>&-

echo APN_BOOT_RECOVERY_LOCK_RELEASED
# --- apn-webui integration ---
MODDIR="${0%/*}"
WEBUI_BIN="$MODDIR/bin/apn-webui"
WEBUI_LOG="$MODDIR/logs/webui.log"
WEBUI_PID="$MODDIR/runtime/webui.pid"
WEBUI_QUEUE="$MODDIR/runtime/apn-actions.queue"

mkdir -p "$MODDIR/logs" "$MODDIR/runtime"
if [ -x "$WEBUI_BIN" ]; then
    if [ -f "$WEBUI_PID" ] && kill -0 "$(cat "$WEBUI_PID")" 2>/dev/null; then
        :
    else
        APN_WEBUI_ADDR="127.0.0.1:8787" APN_QUEUE_FILE="$WEBUI_QUEUE" nohup "$WEBUI_BIN" >>"$WEBUI_LOG" 2>&1 &
        echo $! > "$WEBUI_PID"
    fi
fi
