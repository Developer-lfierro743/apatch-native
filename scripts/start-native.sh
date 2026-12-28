#!/system/bin/sh
set -eu
umask 077
export PATH=/system/bin:/system/xbin

BASE=/data/adb/apatch-native

MODDIR=/data/adb/modules/apatch_native
CG=/sys/fs/cgroup/apatch-native
LAUNCHER=/sys/fs/cgroup/apatch-native-launcher
TB=/system/bin/toybox
RESOURCE_BIN="$MODDIR/bin/apn-cgroup"
LOCKDIR="$BASE/runtime/start.lock.d"

exec >>"$BASE/logs/ubuntu.log" 2>&1

test "$("$TB" id -u)" = 0
test "$(getenforce)" = Enforcing
grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status
grep -Eq "^NoNewPrivs:[[:space:]]+0$" /proc/$$/status
. "$MODDIR/scripts/config.sh"
apn_load_rootfs || exit 1
ROOTFS="$APN_ROOTFS"

apn_load_resources || exit 1
test -x "$RESOURCE_BIN"

test -x "$ROOTFS/sbin/init"
test -x "$MODDIR/scripts/launch.sh"

PORTPID=
PORT_START=
NETPID=
NET_START=
WORKER=
SHUTDOWN_REQUESTED=0
CG_CREATED=0
RESOURCE_TRANSACTION_STARTED=0
LAUNCHER_CREATED=0
FORWARD_CREATED=0
NAT_CREATED=0
FORWARD_IN_CREATED=0
FORWARD_OUT_CREATED=0
POSTROUTING_CREATED=0
RULE_8989_CREATED=0
RULE_8992_CREATED=0
RULE_8991_CREATED=0
VETH_CREATED=0
APN_BOOTSTRAP_DIR=
APN_BOOTSTRAP_TOKEN=

. "$MODDIR/scripts/bootstrap-identity.sh"
. "$MODDIR/scripts/bootstrap-host.sh"
setup_network() {
    CONT_PID="$1"

    ROUTES=$(ip -4 rule show) || return 1

    if printf '%s\n' "$ROUTES" | grep -Eq '^[[:space:]]*(8989|8990|8991|8992):'; then
        echo APN_ROUTING_PRIORITY_CONFLICT
        return 1
    fi

    /system/bin/iptables -w 3 -N APN_FORWARD || return 1
    FORWARD_CREATED=1
    /system/bin/iptables -w 3 -A APN_FORWARD -j DROP || return 1
    /system/bin/iptables -w 3 -t nat -N APN_NAT || return 1
    NAT_CREATED=1
    /system/bin/iptables -w 3 -I FORWARD 1 -i veth-ubuntu0 -j APN_FORWARD || return 1
    FORWARD_IN_CREATED=1
    /system/bin/iptables -w 3 -I FORWARD 1 -o veth-ubuntu0 -j APN_FORWARD || return 1
    FORWARD_OUT_CREATED=1
    /system/bin/iptables -w 3 -t nat -I POSTROUTING 1 -s 10.200.1.2/32 -j APN_NAT || return 1
    POSTROUTING_CREATED=1
    ip -4 rule add pref 8989 to 10.200.1.2/32 lookup main || return 1
    RULE_8989_CREATED=1
    ip link add veth-ubuntu0 type veth peer name eth0 || return 1
    VETH_CREATED=1
    ip -4 rule add pref 8992 from 10.200.1.2/32 iif veth-ubuntu0 unreachable || return 1
    RULE_8992_CREATED=1
    ip link set eth0 netns "$CONT_PID" || return 1
    ip addr add 10.200.1.1/24 dev veth-ubuntu0 || return 1
    ip link set veth-ubuntu0 up || return 1
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip addr add 10.200.1.2/24 dev eth0 || return 1
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip link set eth0 up || return 1
ip link set dev veth-ubuntu0 mtu 1420 || return 1
"$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip link set dev eth0 mtu 1420 || return 1
if ! ip -4 rule show | grep -q "pref 8991 from 10.200.1.2/32 iif veth-ubuntu0 lookup main"; then
    ip -4 rule add pref 8991 from 10.200.1.2/32 iif veth-ubuntu0 lookup main || return 1
    RULE_8991_CREATED=1
fi
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip route add default via 10.200.1.1 || return 1
    (
        child=
        STOP_REQUESTED=0
        trap 'STOP_REQUESTED=1' TERM INT
        while [ "$STOP_REQUESTED" = 0 ]; do
            "$MODDIR/bin/apn-netd" auto &
            child=$!
            child_start=$(apn_process_starttime "$child") || child_start=

            apn_watchdog_wait "$child" || true

            if [ "$STOP_REQUESTED" = 1 ]; then
                if kill -0 "$child" 2>/dev/null; then
                    current=$(apn_process_starttime "$child") || exit 1

                    if [ -z "$child_start" ] ||
                       [ "$current" != "$child_start" ]; then
                        echo APN_DAEMON_IDENTITY_REJECTED
                        exit 1
                    fi

                    kill -TERM "$child" || exit 1
                    apn_wait_child_exit "$child" 15 || {
                        if kill -0 "$child" 2>/dev/null; then
                            echo APN_DAEMON_SHUTDOWN_TIMEOUT
                            exit 1
                        fi
                    }
                fi

                wait "$child" 2>/dev/null || true
                break
            fi

            child=
            /system/bin/iptables-restore --noflush --wait=3 <<'RULES'
*filter
-F APN_FORWARD
-A APN_FORWARD -j DROP
COMMIT
RULES
            /system/bin/ndc ipfwd disable apatch-native || true
            sleep 3
        done
    ) >>"$BASE/logs/netd.log" 2>&1 &
    NETPID=$!
    NET_START=$(apn_process_starttime "$NETPID") || return 1
    echo APATCH_NATIVE_NETWORK_READY
}

start_ports() {
    (
        child=
        STOP_REQUESTED=0
        trap 'STOP_REQUESTED=1' TERM INT
        while [ "$STOP_REQUESTED" = 0 ]; do
            "$MODDIR/bin/apn-portd" "$BASE/config/ports.conf" &
            child=$!
            echo "$child" > "$BASE/runtime/portd.pid"
            child_start=$(apn_process_starttime "$child") || child_start=

            apn_watchdog_wait "$child" || true

            if [ "$STOP_REQUESTED" = 1 ]; then
                if kill -0 "$child" 2>/dev/null; then
                    current=$(apn_process_starttime "$child") || exit 1

                    if [ -z "$child_start" ] ||
                       [ "$current" != "$child_start" ]; then
                        echo APN_DAEMON_IDENTITY_REJECTED
                        exit 1
                    fi

                    kill -TERM "$child" || exit 1
                    apn_wait_child_exit "$child" 15 || {
                        if kill -0 "$child" 2>/dev/null; then
                            echo APN_DAEMON_SHUTDOWN_TIMEOUT
                            exit 1
                        fi
                    }
                fi

                wait "$child" 2>/dev/null || true
                break
            fi

            child=
            rm -f "$BASE/runtime/portd.pid"
            sleep 5
        done
        rm -f "$BASE/runtime/portd.pid"
    ) >>"$BASE/logs/portd.log" 2>&1 &
    PORTPID=$!
    PORT_START=$(apn_process_starttime "$PORTPID") || return 1
}

# Poll the child while allowing deferred shutdown requests.
apn_watchdog_wait() {
    local pid="$1"

    while kill -0 "$pid" 2>/dev/null; do
        if [ "$STOP_REQUESTED" = 1 ]; then
            return 143
        fi

        sleep 1
    done

    wait "$pid" 2>/dev/null || true
    return 0
}

apn_signal_owned_child() {
    local pid="$1"
    local expected="$2"
    local actual parent

    [ -d "/proc/$pid" ] || return 0
    [ -n "$expected" ] || return 1

    actual=$(apn_process_starttime "$pid") || return 1
    [ "$actual" = "$expected" ] || return 1

    parent=$(awk '/^PPid:/ {print $2}' "/proc/$pid/status") || return 1
    [ "$parent" = "$$" ] || return 1

    [ "$(apn_process_starttime "$pid")" = "$expected" ] || return 1

    kill -TERM "$pid"
}

apn_wait_child_exit() {
    local pid="$1"
    local limit="$2"
    local attempts=0

    while kill -0 "$pid" 2>/dev/null; do
        if [ "$attempts" -ge "$limit" ]; then
            return 1
        fi

        attempts=$((attempts + 1))
        sleep 1
    done

    wait "$pid" 2>/dev/null
    return $?
}

cleanup() {
    RC=$?
    CLEANUP_FAILED=0
    trap '' TERM INT
    trap - EXIT
    set +e

    # Keep the lock until the worker and resources are gone.
    if [ -n "$WORKER" ]; then
        ATTEMPTS=0

        while kill -0 "$WORKER" 2>/dev/null; do
            if [ "$ATTEMPTS" -ge 40 ]; then
                echo APN_WORKER_CLEANUP_TIMEOUT
                echo APN_MANUAL_RECOVERY_REQUIRED
                echo APN_START_LOCK_PRESERVED
                exit 1
            fi

            ATTEMPTS=$((ATTEMPTS + 1))
            sleep 1
        done

        wait "$WORKER" || true
    fi

    if [ -n "$PORTPID" ]; then
        if ! apn_signal_owned_child "$PORTPID" "$PORT_START"; then
            echo APN_WATCHDOG_IDENTITY_REJECTED
            echo APN_START_LOCK_PRESERVED
            exit 1
        fi
        if ! apn_wait_child_exit "$PORTPID" 20; then
            echo APN_PORTPID_CLEANUP_TIMEOUT
            echo APN_MANUAL_RECOVERY_REQUIRED
            echo APN_START_LOCK_PRESERVED
            exit 1
        fi
    fi

    if [ -n "$NETPID" ]; then
        if ! apn_signal_owned_child "$NETPID" "$NET_START"; then
            echo APN_WATCHDOG_IDENTITY_REJECTED
            echo APN_START_LOCK_PRESERVED
            exit 1
        fi
        if ! apn_wait_child_exit "$NETPID" 20; then
            echo APN_NETPID_CLEANUP_TIMEOUT
            echo APN_MANUAL_RECOVERY_REQUIRED
            echo APN_START_LOCK_PRESERVED
            exit 1
        fi
        /system/bin/ndc ipfwd disable apatch-native || CLEANUP_FAILED=1

        if ROUTES=$(ip -4 rule show); then
            if printf '%s\n' "$ROUTES" | grep -Eq '^[[:space:]]*8990:'; then
                if printf '%s\n' "$ROUTES" | awk '
                    $1 == "8990:" {
                        count++
                        if ($2 != "from" ||
                            $3 != "10.200.1.2" ||
                            $4 != "iif" ||
                            $5 != "veth-ubuntu0" ||
                            !((NF == 7 && $6 == "lookup") ||
                              (NF == 8 && $6 == "[detached]" &&
                               $7 == "lookup")))
                            invalid=1
                    }
                    END { exit !(count == 1 && !invalid) }
                '; then
                    ip -4 rule del pref 8990 from 10.200.1.2/32 iif veth-ubuntu0 || CLEANUP_FAILED=1
                else
                    echo APN_UNEXPECTED_ROUTING_RULE
                    CLEANUP_FAILED=1
                fi
            fi
        else
            CLEANUP_FAILED=1
        fi
    fi

    if [ "$RULE_8989_CREATED" = 1 ]; then
        ip -4 rule del pref 8989 to 10.200.1.2/32 lookup main || CLEANUP_FAILED=1
    fi

    if [ "$RULE_8992_CREATED" = 1 ]; then
        ip -4 rule del pref 8992 from 10.200.1.2/32 iif veth-ubuntu0 unreachable || CLEANUP_FAILED=1
    fi
if [ "$RULE_8991_CREATED" = 1 ] || ip -4 rule show | grep -q "pref 8991 from 10.200.1.2/32 iif veth-ubuntu0 lookup main"; then
    ip -4 rule del pref 8991 from 10.200.1.2/32 iif veth-ubuntu0 lookup main || CLEANUP_FAILED=1
fi

    if [ "$VETH_CREATED" = 1 ]; then
        if ip link show veth-ubuntu0 >/dev/null 2>&1; then
            ip link del veth-ubuntu0 || CLEANUP_FAILED=1
        fi
    fi

    if [ "$FORWARD_IN_CREATED" = 1 ]; then
        iptables -w 3 -D FORWARD -i veth-ubuntu0 -j APN_FORWARD || CLEANUP_FAILED=1
    fi

    if [ "$FORWARD_OUT_CREATED" = 1 ]; then
        iptables -w 3 -D FORWARD -o veth-ubuntu0 -j APN_FORWARD || CLEANUP_FAILED=1
    fi

    if [ "$POSTROUTING_CREATED" = 1 ]; then
        iptables -w 3 -t nat -D POSTROUTING -s 10.200.1.2/32 -j APN_NAT || CLEANUP_FAILED=1
    fi

    if [ "$FORWARD_CREATED" = 1 ]; then
        iptables -w 3 -F APN_FORWARD || CLEANUP_FAILED=1
        iptables -w 3 -X APN_FORWARD || CLEANUP_FAILED=1
    fi

    if [ "$NAT_CREATED" = 1 ]; then
        iptables -w 3 -t nat -F APN_NAT || CLEANUP_FAILED=1
        iptables -w 3 -t nat -X APN_NAT || CLEANUP_FAILED=1
    fi

    apn_cleanup_bootstrap || CLEANUP_FAILED=1

    if [ "$CG_CREATED" = 1 ]; then
        find "$CG" -depth -type d -exec rmdir {} \; 2>/dev/null || true

        if [ ! -d "$CG" ]; then
            echo APATCH_NATIVE_CGROUP_CLEANED
        else
            echo APATCH_NATIVE_CGROUP_STILL_POPULATED
            CLEANUP_FAILED=1
        fi
    fi

    if [ "$LAUNCHER_CREATED" = 1 ]; then
        if rmdir "$LAUNCHER"; then
            echo APATCH_NATIVE_LAUNCHER_CLEANED
        else
            echo APATCH_NATIVE_LAUNCHER_CLEANUP_REQUIRED
            CLEANUP_FAILED=1
        fi
    fi

    if [ "$RESOURCE_TRANSACTION_STARTED" = 2 ]; then
        echo APN_RESOURCE_TRANSACTION_REQUIRES_RECOVERY
        CLEANUP_FAILED=1
    fi

    if [ "$RESOURCE_TRANSACTION_STARTED" = 1 ]; then
        if "$RESOURCE_BIN" remove; then
            echo APN_HYBRID_RESOURCES_CLEANED
        else
            echo APN_HYBRID_RESOURCE_CLEANUP_REQUIRED
            CLEANUP_FAILED=1
        fi
    fi

    if [ "$CLEANUP_FAILED" = 1 ]; then
        echo APN_MANUAL_RECOVERY_REQUIRED
        echo APN_START_LOCK_PRESERVED
        exit 1
    fi

    if ! rmdir "$LOCKDIR"; then
        echo APN_START_LOCK_RELEASE_FAILED
        exit 1
    fi

    echo APN_RUNTIME_CLEANUP_COMPLETE
    exit "$RC"
}

apn_handle_shutdown() {
    trap '' TERM INT

    echo APN_RUNTIME_SHUTDOWN_REQUESTED

    if [ -n "$WORKER" ]; then
        if PID=$(apn_find_init) && apn_verify_init "$PID"; then
            kill -38 "$PID" || true
        fi
    fi

    exit 1
}

apn_shutdown_checkpoint() {
    if [ "$SHUTDOWN_REQUESTED" = 1 ]; then
        apn_handle_shutdown
    fi
}

. "$MODDIR/scripts/identity.sh"

mkdir "$LOCKDIR" 2>/dev/null || exit 1
trap cleanup EXIT
trap 'SHUTDOWN_REQUESTED=1' TERM INT

# Never silently adopt an existing cgroup.
if [ -e "$CG" ] || [ -e "$LAUNCHER" ]; then
    echo APN_EXISTING_CGROUP_REQUIRES_RECONCILIATION
    exit 1
fi

if [ "$APN_MEMORY_ENABLED" = 1 ]; then
    "$RESOURCE_BIN" inspect || exit 1

    if [ -e "$BASE/runtime/cgroup-state.json" ] ||
       [ -L "$BASE/runtime/cgroup-state.json" ]; then
        echo APN_EXISTING_RESOURCE_STATE_REJECTED
        exit 1
    fi

    if ! "$RESOURCE_BIN" create; then
        RESOURCE_TRANSACTION_STARTED=2
        echo APN_RESOURCE_CREATION_FAILED
        exit 1
    fi

    RESOURCE_TRANSACTION_STARTED=1

    "$RESOURCE_BIN" memory-configure \
        "$APN_MEMORY_RAM_BYTES" \
        "$APN_MEMORY_RAM_SWAP_BYTES" || exit 1

    echo APN_HYBRID_RESOURCES_READY
fi

apn_shutdown_checkpoint

mkdir "$CG"
CG_CREATED=1
chmod 755 "$CG"

mkdir "$CG/init.scope"
apn_shutdown_checkpoint

mkdir "$LAUNCHER"
LAUNCHER_CREATED=1
apn_shutdown_checkpoint

apn_prepare_bootstrap "$BASE/runtime" || exit 1

echo "=== NATIVE UBUNTU START ==="
date

(
    echo 0 > "$CG/cgroup.procs"

    if [ "$APN_MEMORY_ENABLED" = 1 ]; then
        exec "$RESOURCE_BIN" memory-exec \
            "$APN_MEMORY_RAM_BYTES" \
            "$APN_MEMORY_RAM_SWAP_BYTES" \
            "$TB" unshare -m -p -u -i -n -C -f \
            /system/bin/sh \
            "$MODDIR/scripts/launch.sh" "$ROOTFS" \
            "$APN_BOOTSTRAP_DIR" "$APN_BOOTSTRAP_TOKEN"
    fi

    exec "$TB" unshare -m -p -u -i -n -C -f \
        /system/bin/sh \
        "$MODDIR/scripts/launch.sh" "$ROOTFS" \
        "$APN_BOOTSTRAP_DIR" "$APN_BOOTSTRAP_TOKEN"
) </dev/null &

WORKER=$!
echo "APATCH_NATIVE_WORKER_PID=$WORKER"

if ! apn_delegate_bootstrap \
    "$WORKER" "$ROOTFS" "$MODDIR" "$CG" "$LAUNCHER"; then
    echo APN_BOOTSTRAP_DELEGATION_FAILED
    exit 1
fi

apn_shutdown_checkpoint

# Wait briefly for child namespace PID to spawn, then attach veth networking
if SYS_PID=$(apn_wait_init); then
    apn_shutdown_checkpoint
    if setup_network "$SYS_PID"; then
        apn_shutdown_checkpoint
        if ! start_ports; then
            echo APN_PORT_START_FAILED
            apn_handle_shutdown
        fi
    else
        echo APN_NETWORK_SETUP_FAILED

        if apn_verify_init "$SYS_PID"; then
            kill -38 "$SYS_PID" || true
        fi

        exit 1
    fi
else
    echo APN_SYSTEMD_IDENTITY_TIMEOUT
    exit 1
fi

while kill -0 "$WORKER" 2>/dev/null; do
    apn_shutdown_checkpoint
    sleep 1
done

apn_shutdown_checkpoint

set +e
wait "$WORKER"
STATUS=$?
set -e

apn_shutdown_checkpoint
WORKER=

echo "APATCH_NATIVE_EXIT_STATUS=$STATUS"
exit "$STATUS"
