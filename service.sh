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
for name in native devices storage ports; do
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

# Clear any stale lock dirs from an unclean shutdown/reboot
rm -rf "$STATE/runtime/supervisor.lock.d" "$STATE/runtime/start.lock.d" "$STATE/runtime/supervisor.pid" "$STATE/runtime/portd.pid"

echo APATCH_NATIVE_CLEAN_CONTEXT_OK
echo APATCH_NATIVE_SUPERVISOR_STARTING

"$SH" "$MODDIR/scripts/supervisor.sh" </dev/null >/dev/null 2>&1 &
