#!/system/bin/sh
set -eu
umask 077

BASE=/data/adb/apatch-native
ROOTFS=/data/adb/boston-seccomp-test/rootfs
MODDIR=/data/adb/modules/apatch_native
CG=/sys/fs/cgroup/apatch-native
TB=/system/bin/toybox
LOCKDIR="$BASE/runtime/start.lock.d"

exec >>"$BASE/logs/ubuntu.log" 2>&1

test "$("$TB" id -u)" = 0
test "$(getenforce)" = Enforcing
grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status
grep -Eq "^NoNewPrivs:[[:space:]]+0$" /proc/$$/status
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

setup_network() {
    CONT_PID="$1"

    # Clean old veth if leftover
    ip link del veth-ubuntu0 2>/dev/null || true

    # Create veth pair and move peer into container network namespace
    ip link add veth-ubuntu0 type veth peer name eth0
    ip link set eth0 netns "$CONT_PID"

    # Configure host side (10.200.1.1/24)
    ip addr add 10.200.1.1/24 dev veth-ubuntu0
    ip link set veth-ubuntu0 up

    # Configure container side (10.200.1.2/24 -> gateway 10.200.1.1)
    /data/data/com.termux/files/usr/bin/nsenter -t "$CONT_PID" -n -- ip addr add 10.200.1.2/24 dev eth0
    /data/data/com.termux/files/usr/bin/nsenter -t "$CONT_PID" -n -- ip link set eth0 up
    /data/data/com.termux/files/usr/bin/nsenter -t "$CONT_PID" -n -- ip route add default via 10.200.1.1

    # Enable IPv4 forwarding
    echo 1 > /proc/sys/net/ipv4/ip_forward

    # Bypass Android per-app fwmark policy routing for container subnet
    ip rule del from 10.200.1.0/24 lookup main 2>/dev/null || true
    ip rule add from 10.200.1.0/24 lookup main pref 9000
    ip route replace 10.200.1.0/24 dev veth-ubuntu0 table main

    # Ensure active uplink default route exists in main table (for Wi-Fi wlan0 or mobile data)
    UPLINK=$(ip route get 8.8.8.8 2>/dev/null | awk "{for(i=1;i<=NF;i++) if(\$i==\"dev\") print \$(i+1)}" | head -n 1)
    GW=$(ip route get 8.8.8.8 2>/dev/null | awk "{for(i=1;i<=NF;i++) if(\$i==\"via\") print \$(i+1)}" | head -n 1)
    if [ -n "$UPLINK" ]; then
        if [ -n "$GW" ]; then
            ip route replace default via "$GW" dev "$UPLINK" table main 2>/dev/null || true
        else
            ip route replace default dev "$UPLINK" table main 2>/dev/null || true
        fi
    fi

    # NAT Masquerade + Forwarding rules
    iptables -t nat -C POSTROUTING -s 10.200.1.0/24 -j MASQUERADE 2>/dev/null || \
        iptables -t nat -A POSTROUTING -s 10.200.1.0/24 -j MASQUERADE
    iptables -C FORWARD -i veth-ubuntu0 -j ACCEPT 2>/dev/null || \
        iptables -A FORWARD -i veth-ubuntu0 -j ACCEPT
    iptables -C FORWARD -o veth-ubuntu0 -m state --state RELATED,ESTABLISHED -j ACCEPT 2>/dev/null || \
        iptables -A FORWARD -o veth-ubuntu0 -m state --state RELATED,ESTABLISHED -j ACCEPT

    echo "APATCH_NATIVE_NETWORK_READY (10.200.1.2 -> $UPLINK)"
}

cleanup() {
    rmdir "$LOCKDIR" 2>/dev/null || true
    ip link del veth-ubuntu0 2>/dev/null || true
    ip rule del from 10.200.1.0/24 lookup main pref 9000 2>/dev/null || true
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
sleep 2
SYS_PID=$(pgrep -P "$WORKER" | head -n 1)
if [ -n "$SYS_PID" ]; then
    setup_network "$SYS_PID"
fi

set +e
wait "$WORKER"
STATUS=$?
set -e

echo "APATCH_NATIVE_EXIT_STATUS=$STATUS"
exit "$STATUS"
