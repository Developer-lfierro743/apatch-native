#!/system/bin/sh
set -eu
umask 077
export PATH=/system/bin:/system/xbin

BASE=/data/adb/apatch-native

MODDIR=/data/adb/modules/apatch_native
CG=/sys/fs/cgroup/apatch-native
TB=/system/bin/toybox
LOCKDIR="$BASE/runtime/start.lock.d"

exec >>"$BASE/logs/ubuntu.log" 2>&1

test "$("$TB" id -u)" = 0
test "$(getenforce)" = Enforcing
grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status
grep -Eq "^NoNewPrivs:[[:space:]]+0$" /proc/$$/status
. "$MODDIR/scripts/config.sh"
apn_load_rootfs || exit 1
ROOTFS="$APN_ROOTFS"

test -x "$ROOTFS/sbin/init"
test -x "$MODDIR/scripts/launch.sh"

mkdir "$LOCKDIR" 2>/dev/null || exit 1

if [ -e "$CG" ]; then
    if [ -z "$(find "$CG" -name cgroup.procs -exec cat {} + 2>/dev/null)" ]; then
        find "$CG" -depth -type d -exec rmdir {} \; 2>/dev/null || true
    else
        echo APATCH_NATIVE_CGROUP_ALREADY_RUNNING
        rmdir "$LOCKDIR" 2>/dev/null || true
        exit 0
    fi
fi

mkdir "$CG"
chmod 755 "$CG"

PORTPID=
NETPID=
setup_network() {
    CONT_PID="$1"
    /system/bin/iptables -w 3 -N APN_FORWARD || return 1
    /system/bin/iptables -w 3 -A APN_FORWARD -j DROP || return 1
    /system/bin/iptables -w 3 -t nat -N APN_NAT || return 1
    /system/bin/iptables -w 3 -I FORWARD 1 -i veth-ubuntu0 -j APN_FORWARD || return 1
    /system/bin/iptables -w 3 -I FORWARD 1 -o veth-ubuntu0 -j APN_FORWARD || return 1
    /system/bin/iptables -w 3 -t nat -I POSTROUTING 1 -s 10.200.1.2/32 -j APN_NAT || return 1
    ip -4 rule add pref 8989 to 10.200.1.2/32 lookup main || return 1
    ip -4 rule add pref 8992 from 10.200.1.2/32 iif veth-ubuntu0 unreachable || return 1
    ip link add veth-ubuntu0 type veth peer name eth0 || return 1
    ip link set eth0 netns "$CONT_PID" || return 1
    ip addr add 10.200.1.1/24 dev veth-ubuntu0 || return 1
    ip link set veth-ubuntu0 up || return 1
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip addr add 10.200.1.2/24 dev eth0 || return 1
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip link set eth0 up || return 1
    "$TB" nsenter -t "$CONT_PID" -n -- /system/bin/ip route add default via 10.200.1.1 || return 1
    (
        child=
        trap 'if [ -n "$child" ]; then kill -TERM "$child" 2>/dev/null || true; wait "$child" || true; fi; exit 0' TERM INT
        while true; do
            "$MODDIR/bin/apn-netd" auto &
            child=$!
            wait "$child" || true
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
    echo APATCH_NATIVE_NETWORK_READY
}

start_ports() {
    (
        child=
        trap 'if [ -n "$child" ]; then kill -TERM "$child" 2>/dev/null || true; wait "$child" || true; fi; rm -f "$BASE/runtime/portd.pid"; exit 0' TERM INT
        while true; do
            "$MODDIR/bin/apn-portd" "$BASE/config/ports.conf" &
            child=$!
            echo "$child" > "$BASE/runtime/portd.pid"
            wait "$child" || true
            child=
            rm -f "$BASE/runtime/portd.pid"
            sleep 5
        done
    ) >>"$BASE/logs/portd.log" 2>&1 &
    PORTPID=$!
}

cleanup() {
    if [ -n "$PORTPID" ]; then kill -TERM "$PORTPID" 2>/dev/null || true; wait "$PORTPID" || true; fi
    if [ -n "$NETPID" ]; then kill -TERM "$NETPID" 2>/dev/null || true; wait "$NETPID" || true; fi
    ip link del veth-ubuntu0 2>/dev/null || true
    /system/bin/ndc ipfwd disable apatch-native || true
    ip -4 rule del pref 8989 to 10.200.1.2/32 lookup main 2>/dev/null || true
    ip -4 rule del pref 8990 from 10.200.1.2/32 iif veth-ubuntu0 2>/dev/null || true
    ip -4 rule del pref 8992 from 10.200.1.2/32 iif veth-ubuntu0 unreachable 2>/dev/null || true
    iptables -w 3 -D FORWARD -i veth-ubuntu0 -j APN_FORWARD 2>/dev/null || true
    iptables -w 3 -D FORWARD -o veth-ubuntu0 -j APN_FORWARD 2>/dev/null || true
    iptables -w 3 -t nat -D POSTROUTING -s 10.200.1.2/32 -j APN_NAT 2>/dev/null || true
    iptables -w 3 -F APN_FORWARD 2>/dev/null || true
    iptables -w 3 -X APN_FORWARD 2>/dev/null || true
    iptables -w 3 -t nat -F APN_NAT 2>/dev/null || true
    iptables -w 3 -t nat -X APN_NAT 2>/dev/null || true
    rmdir "$LOCKDIR" 2>/dev/null || true
    if [ -d "$CG" ]; then
        find "$CG" -depth -type d -exec rmdir {} \; 2>/dev/null || true
        if [ ! -d "$CG" ]; then
            echo APATCH_NATIVE_CGROUP_CLEANED
        else
            echo APATCH_NATIVE_CGROUP_STILL_POPULATED
        fi
    fi
}

trap cleanup EXIT

echo "=== NATIVE UBUNTU START ==="
date

(
    echo 0 > "$CG/cgroup.procs"

    exec "$TB" unshare -m -p -u -i -n -C -f \
        /system/bin/sh \
        "$MODDIR/scripts/launch.sh" "$ROOTFS"
) </dev/null &

WORKER=$!
echo "APATCH_NATIVE_WORKER_PID=$WORKER"

# Wait briefly for child namespace PID to spawn, then attach veth networking
. "$MODDIR/scripts/identity.sh"
if SYS_PID=$(apn_wait_init); then
    if setup_network "$SYS_PID"; then
        start_ports
    else
        echo APN_NETWORK_SETUP_FAILED
    fi
fi

set +e
wait "$WORKER"
STATUS=$?
set -e

echo "APATCH_NATIVE_EXIT_STATUS=$STATUS"
exit "$STATUS"
