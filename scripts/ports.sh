#!/system/bin/sh

APN_PORTS_CONFIG="${APN_PORTS_CONFIG:-/data/adb/modules/apatch_native/config/ports.conf}"
APN_PORT_BIND=127.0.0.1
APN_PORT_GUEST=10.200.1.2

apn_valid_port() {
    case "$1" in
        ''|*[!0-9]*|0*) return 1 ;;
    esac

    [ "${#1}" -le 5 ] &&
    [ "$1" -ge 1 ] &&
    [ "$1" -le 65535 ]
}

apn_valid_ipv4() {
    printf '%s\n' "$1" | awk -F. '
        NF != 4 { exit 1 }
        {
            for (i = 1; i <= 4; i++) {
                if ($i !~ /^[0-9]+$/ ||
                    length($i) > 3 ||
                    (length($i) > 1 && $i ~ /^0/) ||
                    $i > 255) exit 1
            }
        }
    '
}

apn_ports_parse() {
    local mapping bind extra guest host seen line count

    seen=" "
    count=0

    [ -r "$APN_PORTS_CONFIG" ] || return 1

    while IFS= read -r line || [ -n "$line" ]; do
        read -r mapping bind extra <<END
$line
END

        case "$mapping" in
            ''|\#*) continue ;;
        esac

        [ -z "$extra" ] || return 1

        bind="${bind:-$APN_PORT_BIND}"

        guest="${mapping%%:*}"
        host="${mapping#*:}"

        if [ "$guest" = "$mapping" ] ||
           ! apn_valid_port "$guest" ||
           ! apn_valid_port "$host" ||
           ! apn_valid_ipv4 "$bind"; then
            echo "INVALID_MAPPING: $line" >&2
            return 1
        fi

        case "$seen" in
            *" $host "*)
                echo "DUPLICATE_HOST_PORT: $host" >&2
                return 1 ;;
        esac

        seen="$seen$host "
        count=$((count + 1))

        if [ "$1" = "list" ]; then
            printf 'TCP  %-22s %-22s\n' \
                "$APN_PORT_GUEST:$guest" "$bind:$host"
        fi
    done < "$APN_PORTS_CONFIG"

    return 0
}

apn_ports_validate() {
    apn_ports_parse validate || return 1
    echo APATCH_NATIVE_PORT_CONFIG_VALID
}

apn_ports_list() {
    apn_ports_validate >/dev/null || return 1

    printf '%-4s %-22s %-22s\n' \
        PROTO UBUNTU_GUEST ANDROID_HOST

    apn_ports_parse list
}
