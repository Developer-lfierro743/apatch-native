#!/system/bin/sh

APN_IP=/system/bin/ip
APN_IPT=/system/bin/iptables
APN_TB=/system/bin/toybox

APN_HOST_IF=veth-ubuntu0
APN_GUEST_IF=eth0
APN_HOST_IP=10.200.1.1
APN_GUEST_IP=10.200.1.2
APN_UPLINK=wlan0

apn_firewall_up() {
    "$APN_IPT" -C FORWARD \
        -i "$APN_HOST_IF" -o "$APN_UPLINK" \
        -s "$APN_GUEST_IP/32" \
        -m state --state NEW,ESTABLISHED,RELATED \
        -j ACCEPT 2>/dev/null ||
    "$APN_IPT" -I FORWARD 1 \
        -i "$APN_HOST_IF" -o "$APN_UPLINK" \
        -s "$APN_GUEST_IP/32" \
        -m state --state NEW,ESTABLISHED,RELATED \
        -j ACCEPT || return 1

    "$APN_IPT" -C FORWARD \
        -i "$APN_UPLINK" -o "$APN_HOST_IF" \
        -d "$APN_GUEST_IP/32" \
        -m state --state ESTABLISHED,RELATED \
        -j ACCEPT 2>/dev/null ||
    "$APN_IPT" -I FORWARD 1 \
        -i "$APN_UPLINK" -o "$APN_HOST_IF" \
        -d "$APN_GUEST_IP/32" \
        -m state --state ESTABLISHED,RELATED \
        -j ACCEPT || return 1

    "$APN_IPT" -t nat -C POSTROUTING \
        -s "$APN_GUEST_IP/32" \
        -o "$APN_UPLINK" \
        -j MASQUERADE 2>/dev/null ||
    "$APN_IPT" -t nat -A POSTROUTING \
        -s "$APN_GUEST_IP/32" \
        -o "$APN_UPLINK" \
        -j MASQUERADE || return 1
}

apn_firewall_down() {
    "$APN_IPT" -D FORWARD \
        -i "$APN_HOST_IF" -o "$APN_UPLINK" \
        -s "$APN_GUEST_IP/32" \
        -m state --state NEW,ESTABLISHED,RELATED \
        -j ACCEPT 2>/dev/null || true

    "$APN_IPT" -D FORWARD \
        -i "$APN_UPLINK" -o "$APN_HOST_IF" \
        -d "$APN_GUEST_IP/32" \
        -m state --state ESTABLISHED,RELATED \
        -j ACCEPT 2>/dev/null || true

    "$APN_IPT" -t nat -D POSTROUTING \
        -s "$APN_GUEST_IP/32" \
        -o "$APN_UPLINK" \
        -j MASQUERADE 2>/dev/null || true
}

apn_routes_up() {
    "$APN_IP" rule add pref 8990 \
        iif "$APN_HOST_IF" \
        from "$APN_GUEST_IP/32" \
        lookup "$APN_UPLINK" || return 1

    "$APN_IP" rule add pref 8991 \
        iif "$APN_UPLINK" \
        to "$APN_GUEST_IP/32" \
        lookup main || return 1
}

apn_routes_down() {
    "$APN_IP" rule del pref 8990 \
        iif "$APN_HOST_IF" \
        from "$APN_GUEST_IP/32" \
        lookup "$APN_UPLINK" 2>/dev/null || true

    "$APN_IP" rule del pref 8991 \
        iif "$APN_UPLINK" \
        to "$APN_GUEST_IP/32" \
        lookup main 2>/dev/null || true
}

apn_network_status() {
    echo "=== APATCH-NATIVE NETWORK ==="

    "$APN_IP" -4 addr show dev "$APN_HOST_IF"

    "$APN_IP" route get 1.1.1.1 \
        from "$APN_GUEST_IP" \
        iif "$APN_HOST_IF"

    "$APN_IP" route get "$APN_GUEST_IP" \
        from 1.1.1.1 \
        iif "$APN_UPLINK"
}
