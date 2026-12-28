#!/system/bin/sh

APN_CONFIG=/data/adb/apatch-native/config/native.conf

apn_load_rootfs() {
    local conf="${1:-$APN_CONFIG}"
    local value canonical

    [ -f "$conf" ] && [ ! -L "$conf" ] || {
        echo APN_CONFIG_MISSING >&2
        return 1
    }

    local metadata

    metadata=$(stat -c '%u:%g:%a' "$conf") || {
        echo APN_CONFIG_STAT_FAILED >&2
        return 1
    }

    [ "$metadata" = "0:0:600" ] || {
        echo APN_CONFIG_PERMISSIONS_REJECTED >&2
        return 1
    }

    value=$(awk '
        /^ROOTFS=/ {
            count++
            value=substr($0,8)
        }
        END {
            if (count != 1 || value == "")
                exit 1
            print value
        }
    ' "$conf") || {
        echo APN_ROOTFS_CONFIG_INVALID >&2
        return 1
    }

    case "$value" in
        /data/adb/*) ;;
        *)
            echo APN_ROOTFS_PATH_REJECTED >&2
            return 1
            ;;
    esac

    canonical=$(readlink -f "$value") || return 1

    [ "$canonical" = "$value" ] || {
        echo APN_ROOTFS_NONCANONICAL >&2
        return 1
    }

    [ -d "$canonical" ] &&
    [ -x "$canonical/bin/bash" ] &&
    [ -x "$canonical/sbin/init" ] &&
    [ -x "$canonical/lib/systemd/systemd" ] &&
    [ -f "$canonical/etc/os-release" ] || {
        echo APN_ROOTFS_INCOMPLETE >&2
        return 1
    }

    APN_ROOTFS="$canonical"
}

apn_load_ssh_user() {
    local conf="${1:-$APN_CONFIG}"
    local metadata value

    [ -f "$conf" ] && [ ! -L "$conf" ] || return 1

    metadata=$(stat -c '%u:%g:%a' "$conf") || return 1
    [ "$metadata" = "0:0:600" ] || return 1

    value=$(awk '
        /^SSH_USER=/ {
            count++
            value=substr($0,10)
        }
        END {
            if (count != 1 || value == "")
                exit 1
            print value
        }
    ' "$conf") || {
        echo APN_SSH_USER_INVALID >&2
        return 1
    }

    printf '%s\n' "$value" |
        grep -Eq '^[a-z_][a-z0-9_-]{0,31}$' || {
        echo APN_SSH_USER_REJECTED >&2
        return 1
    }

    APN_SSH_USER="$value"
}

apn_load_resources() {
    local conf="${1:-/data/adb/apatch-native/config/resources.conf}"
    local metadata values

    [ -f "$conf" ] && [ ! -L "$conf" ] || return 1

    metadata=$(stat -c '%u:%g:%a' "$conf") || return 1
    [ "$metadata" = "0:0:600" ] || return 1

    values=$(awk '
        /^[[:space:]]*#/ || /^[[:space:]]*$/ { next }

        /^MEMORY_ENABLED=[01]$/ {
            enabled=substr($0,index($0,"=")+1)
            e++
            next
        }

        /^MEMORY_RAM_BYTES=[0-9]+$/ {
            ram=substr($0,index($0,"=")+1)
            r++
            next
        }

        /^MEMORY_RAM_SWAP_BYTES=[0-9]+$/ {
            combined=substr($0,index($0,"=")+1)
            c++
            next
        }

        { invalid=1 }

        END {
            if (invalid || e != 1 || r != 1 || c != 1)
                exit 1

            print enabled, ram, combined
        }
    ' "$conf") || {
        echo APN_RESOURCE_CONFIG_INVALID >&2
        return 1
    }

    read -r APN_MEMORY_ENABLED \
        APN_MEMORY_RAM_BYTES \
        APN_MEMORY_RAM_SWAP_BYTES <<APN_VALUES
$values
APN_VALUES
}
