#!/system/bin/sh

APN_PORTS_CONFIG="${APN_PORTS_CONFIG:-/data/adb/modules/apatch_native/config/ports.conf}"
APN_PORT_BIND=127.0.0.1
APN_PORT_GUEST=10.200.1.2

apn_valid_port() {
    case "$1" in
        ''|*[!0-9]*) return 1 ;;
    esac

    [ "${#1}" -le 5 ] || return 1

    case "$1" in
        0*) return 1 ;;
    esac

    [ "$1" -ge 1 ] &&
    [ "$1" -le 65535 ]
}

apn_ports_validate() {
    local mapping guest host seen

    seen=" "

    [ -r "$APN_PORTS_CONFIG" ] || return 1

    while IFS= read -r mapping || [ -n "$mapping" ]; do
        case "$mapping" in
            ''|\#*) continue ;;
        esac

        guest="${mapping%%:*}"
        host="${mapping#*:}"

        if [ "$guest" = "$mapping" ]; then
            echo "INVALID_MAPPING: $mapping" >&2
            return 1
        fi

        if ! apn_valid_port "$guest" ||
           ! apn_valid_port "$host"; then
            echo "INVALID_PORT: $mapping" >&2
            return 1
        fi

        case "$seen" in
            *" $host "*)
                echo "DUPLICATE_HOST_PORT: $host" >&2
                return 1
                ;;
        esac

        seen="$seen$host "
    done < "$APN_PORTS_CONFIG"

    echo APATCH_NATIVE_PORT_CONFIG_VALID
}

apn_ports_list() {
    local mapping guest host

    apn_ports_validate >/dev/null || return 1

    while IFS= read -r mapping || [ -n "$mapping" ]; do
        case "$mapping" in
            ''|\#*) continue ;;
        esac

        guest="${mapping%%:*}"
        host="${mapping#*:}"

        echo "TCP $APN_PORT_BIND:$host -> $APN_PORT_GUEST:$guest"
    done < "$APN_PORTS_CONFIG"
}
