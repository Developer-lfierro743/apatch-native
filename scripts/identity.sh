#!/system/bin/sh

APN_CGROUP=/sys/fs/cgroup/apatch-native
. /data/adb/modules/apatch_native/scripts/config.sh

apn_verify_init() {
    apn_load_rootfs || return 1
    local pid="$1"

    case "$pid" in
        ''|*[!0-9]*) return 1 ;;
    esac

    [ "$pid" -gt 1 ] || return 1
    [ -r "/proc/$pid/status" ] || return 1

    # Must be PID 1 inside a nested PID namespace.
    awk '
        /^NSpid:/ {
            if (NF >= 3 && $NF == 1) valid=1
        }
        END { exit !valid }
    ' "/proc/$pid/status" || return 1

    # Must not share Android init namespaces.
    [ "$(readlink "/proc/$pid/ns/pid")" != \
      "$(readlink /proc/1/ns/pid)" ] || return 1

    [ "$(readlink "/proc/$pid/ns/mnt")" != \
      "$(readlink /proc/1/ns/mnt)" ] || return 1

    [ "$(readlink "/proc/$pid/ns/net")" != \
      "$(readlink /proc/1/ns/net)" ] || return 1

    # Must belong to our dedicated cgroup.
    grep -Eq '^0::/apatch-native(/|$)' \
        "/proc/$pid/cgroup" || return 1

    # Must have the expected root filesystem.
    local actual expected

    actual=$(stat -Lc '%d:%i' "/proc/$pid/root") || return 1
    expected=$(stat -Lc '%d:%i' "$APN_ROOTFS") || return 1

    [ "$actual" = "$expected" ] || return 1

    # Must be the expected systemd executable.
    actual=$(stat -Lc '%d:%i' "/proc/$pid/exe") || return 1
    expected=$(stat -Lc '%d:%i' \
        "$APN_ROOTFS/lib/systemd/systemd") || return 1

    [ "$actual" = "$expected" ] || return 1
}

apn_find_init() {
    [ -d "$APN_CGROUP" ] || return 1

    local candidates pid

    candidates=$(find "$APN_CGROUP" \
        -name cgroup.procs \
        -exec cat {} \; 2>/dev/null) || return 1

    for pid in $candidates; do
        if apn_verify_init "$pid"; then
            echo "$pid"
            return 0
        fi
    done

    return 1
}

apn_wait_init() {
    local attempts=0
    local pid

    while [ "$attempts" -lt 30 ]; do
        if pid=$(apn_find_init); then
            echo "$pid"
            return 0
        fi

        attempts=$((attempts + 1))
        sleep 1
    done

    echo APATCH_NATIVE_INIT_TIMEOUT >&2
    return 1
}
