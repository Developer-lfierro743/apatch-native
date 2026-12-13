#!/system/bin/sh

APN_PREFIX=24

apn_veth_down() {
    apn_firewall_down
    apn_routes_down

    "$APN_IP" link del "$APN_HOST_IF" \
        2>/dev/null || true
}

apn_veth_configure() {
    local pid="$1"

    apn_verify_init "$pid" || return 1

    "$APN_IP" link add "$APN_HOST_IF" \
        type veth peer name apn-peer0 || return 1

    "$APN_IP" link set apn-peer0 \
        netns "$pid" || return 1

    "$APN_IP" addr add \
        "$APN_HOST_IP/$APN_PREFIX" \
        dev "$APN_HOST_IF" || return 1

    "$APN_IP" link set "$APN_HOST_IF" up || return 1

    apn_verify_init "$pid" || return 1

    "$APN_TB" nsenter -t "$pid" -n -- \
        "$APN_IP" link set apn-peer0 \
        name "$APN_GUEST_IF" || return 1

    "$APN_TB" nsenter -t "$pid" -n -- \
        "$APN_IP" addr add \
        "$APN_GUEST_IP/$APN_PREFIX" \
        dev "$APN_GUEST_IF" || return 1

    "$APN_TB" nsenter -t "$pid" -n -- \
        "$APN_IP" link set "$APN_GUEST_IF" up || return 1

    "$APN_TB" nsenter -t "$pid" -n -- \
        "$APN_IP" route replace default \
        via "$APN_HOST_IP" \
        dev "$APN_GUEST_IF" || return 1

    apn_routes_up || return 1
    apn_firewall_up || return 1
}

apn_veth_up() {
    local pid="$1"

    apn_verify_init "$pid" || {
        echo APATCH_NATIVE_INVALID_INIT >&2
        return 1
    }

    if "$APN_IP" link show "$APN_HOST_IF" \
        >/dev/null 2>&1; then
        echo APATCH_NATIVE_VETH_ALREADY_EXISTS >&2
        return 1
    fi

    if [ "$(cat /proc/sys/net/ipv4/ip_forward)" != 1 ]; then
        echo APATCH_NATIVE_FORWARDING_DISABLED >&2
        return 1
    fi

    if ! apn_veth_configure "$pid"; then
        echo APATCH_NATIVE_NETWORK_SETUP_FAILED >&2
        apn_veth_down
        return 1
    fi

    echo APATCH_NATIVE_VETH_READY
    echo APATCH_NATIVE_NETWORK_CONFIGURED
}
