#!/system/bin/sh

apn_prepare_bootstrap() {
    local runtime="$1"

    APN_BOOTSTRAP_DIR=$(mktemp -d \
        "$runtime/bootstrap.XXXXXXXX") || return 1

    APN_BOOTSTRAP_TOKEN=$(tr -d "-" \
        < /proc/sys/kernel/random/uuid) || return 1

    [ "${#APN_BOOTSTRAP_TOKEN}" -eq 32 ] || return 1

    [ "$(stat -c '%u:%g:%a' "$APN_BOOTSTRAP_DIR")" = \
        "0:0:700" ] || return 1

    return 0
}

apn_delegate_bootstrap() {
    local worker="$1"
    local rootfs="$2"
    local moddir="$3"
    local cg="$4"
    local launcher="$5"

    local child worker_start child_start
    local attempts=0 ns_before parent

    while [ ! -f "$APN_BOOTSTRAP_DIR/ready" ]; do
        attempts=$((attempts + 1))
        [ "$attempts" -lt 10 ] || return 1
        sleep 1 || return 1
    done

    [ ! -L "$APN_BOOTSTRAP_DIR/ready" ] || return 1

    [ "$(cat "$APN_BOOTSTRAP_DIR/ready")" = \
        "$APN_BOOTSTRAP_TOKEN" ] || return 1

    child=$(cat "/proc/$worker/task/$worker/children" |
        xargs) || return 1

    case "$child" in
        ''|*[!0-9]*) return 1 ;;
    esac

    worker_start=$(apn_process_starttime "$worker") \
        || return 1

    child_start=$(apn_process_starttime "$child") \
        || return 1

    apn_verify_bootstrap \
        "$worker" "$child" \
        "$worker_start" "$child_start" \
        apatch-native || return 1

    parent=$(awk '/^PPid:/ {print $2}' \
        "/proc/$worker/status") || return 1

    [ "$parent" = "$$" ] || return 1

    printf '%s\000' \
        /system/bin/toybox unshare -m -p -u -i -n -C -f \
        /system/bin/sh "$moddir/scripts/launch.sh" \
        "$rootfs" "$APN_BOOTSTRAP_DIR" \
        "$APN_BOOTSTRAP_TOKEN" \
        > "$APN_BOOTSTRAP_DIR/worker.expected" || return 1

    printf '%s\000' \
        /system/bin/sh "$moddir/scripts/launch.sh" \
        "$rootfs" "$APN_BOOTSTRAP_DIR" \
        "$APN_BOOTSTRAP_TOKEN" \
        > "$APN_BOOTSTRAP_DIR/child.expected" || return 1

    /system/bin/toybox cmp \
        "$APN_BOOTSTRAP_DIR/worker.expected" \
        "/proc/$worker/cmdline" || return 1

    /system/bin/toybox cmp \
        "$APN_BOOTSTRAP_DIR/child.expected" \
        "/proc/$child/cmdline" || return 1

    [ "$(cat "$cg/cgroup.procs")" = "$worker" ] \
        || return 1

    [ -z "$(cat "$launcher/cgroup.procs")" ] \
        || return 1

    ns_before=$(readlink "/proc/$child/ns/cgroup") \
        || return 1

    apn_verify_bootstrap \
        "$worker" "$child" \
        "$worker_start" "$child_start" \
        apatch-native || return 1

    echo "$worker" > "$launcher/cgroup.procs" \
        || return 1

    [ "$(cat "$launcher/cgroup.procs")" = "$worker" ] \
        || return 1

    [ -z "$(cat "$cg/cgroup.procs")" ] \
        || return 1

    grep -Fxq "0::/apatch-native/init.scope" \
        "/proc/$child/cgroup" || return 1

    echo APN_AUTOMATIC_LAUNCHER_PLACEMENT_VERIFIED

    if grep -qw pids /sys/fs/cgroup/cgroup.subtree_control; then
        echo +pids > "$cg/cgroup.subtree_control" \
            || return 1

        grep -qw pids "$cg/cgroup.subtree_control" \
            || return 1

        [ -f "$cg/init.scope/pids.max" ] || return 1

        echo APN_AUTOMATIC_PID_DELEGATION_VERIFIED
    else
        echo APN_HOST_PID_DELEGATION_UNAVAILABLE
    fi

    [ "$(readlink "/proc/$child/ns/cgroup")" = \
        "$ns_before" ] || return 1

    [ "$(apn_process_starttime "$worker")" = \
        "$worker_start" ] || return 1

    [ "$(apn_process_starttime "$child")" = \
        "$child_start" ] || return 1

    printf '%s\n' "$APN_BOOTSTRAP_TOKEN" \
        > "$APN_BOOTSTRAP_DIR/release.tmp" || return 1

    mv "$APN_BOOTSTRAP_DIR/release.tmp" \
        "$APN_BOOTSTRAP_DIR/release" || return 1

    echo APN_PRODUCTION_BOOTSTRAP_RELEASED
    return 0
}

apn_cleanup_bootstrap() {
    [ -n "${APN_BOOTSTRAP_DIR:-}" ] || return 0

    case "$APN_BOOTSTRAP_DIR" in
        /data/adb/apatch-native/runtime/bootstrap.*) ;;
        *) return 1 ;;
    esac

    [ ! -L "$APN_BOOTSTRAP_DIR" ] || return 1

    rm -f \
        "$APN_BOOTSTRAP_DIR/ready" \
        "$APN_BOOTSTRAP_DIR/ready.tmp" \
        "$APN_BOOTSTRAP_DIR/release" \
        "$APN_BOOTSTRAP_DIR/release.tmp" \
        "$APN_BOOTSTRAP_DIR/worker.expected" \
        "$APN_BOOTSTRAP_DIR/child.expected" || return 1

    rmdir "$APN_BOOTSTRAP_DIR" || return 1

    APN_BOOTSTRAP_DIR=
    APN_BOOTSTRAP_TOKEN=

    return 0
}
