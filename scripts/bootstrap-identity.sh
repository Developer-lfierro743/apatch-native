#!/system/bin/sh

apn_process_starttime() {
    local pid="$1"
    local line rest

    case "$pid" in
        ''|*[!0-9]*) return 1 ;;
    esac

    line=$(cat "/proc/$pid/stat") || return 1
    rest="${line##*) }"

    printf '%s\n' "$rest" | awk '
        NF >= 20 && $20 ~ /^[0-9]+$/ {
            print $20
            valid=1
        }
        END { exit !valid }
    '
}

apn_verify_bootstrap() {
    local worker="$1"
    local child="$2"
    local worker_start="$3"
    local child_start="$4"
    local group="${5:-apatch-native}"
    local ns parent actual expected

    case "$worker_start" in
        ''|*[!0-9]*) return 1 ;;
    esac

    case "$child_start" in
        ''|*[!0-9]*) return 1 ;;
    esac

    case "$group" in
        apatch-native|apn-bootstrap-test) ;;
        *) return 1 ;;
    esac

    case "$worker" in
        ''|*[!0-9]*) return 1 ;;
    esac

    case "$child" in
        ''|*[!0-9]*) return 1 ;;
    esac

    [ "$worker" -gt 1 ] || return 1
    [ "$child" -gt 1 ] || return 1
    [ "$worker" != "$child" ] || return 1

    [ "$(apn_process_starttime "$worker")" = \
      "$worker_start" ] || return 1

    [ "$(apn_process_starttime "$child")" = \
      "$child_start" ] || return 1

    actual=$(stat -Lc '%d:%i' "/proc/$worker/exe") \
        || return 1

    expected=$(stat -Lc '%d:%i' /system/bin/toybox) \
        || return 1

    [ "$actual" = "$expected" ] || return 1

    actual=$(stat -Lc '%d:%i' "/proc/$child/exe") \
        || return 1

    expected=$(stat -Lc '%d:%i' /system/bin/sh) \
        || return 1

    [ "$actual" = "$expected" ] || return 1

    parent=$(awk '/^PPid:/ {print $2}' \
        "/proc/$child/status") || return 1

    [ "$parent" = "$worker" ] || return 1

    awk '
        /^NSpid:/ {
            if (NF >= 3 && $NF == 1) valid=1
        }
        END { exit !valid }
    ' "/proc/$child/status" || return 1

    [ "$(readlink "/proc/$worker/ns/pid")" = \
      "$(readlink /proc/1/ns/pid)" ] || return 1

    [ "$(readlink "/proc/$child/ns/pid")" != \
      "$(readlink /proc/1/ns/pid)" ] || return 1

    for ns in cgroup mnt net ipc uts; do
        actual=$(readlink "/proc/$child/ns/$ns") \
            || return 1

        expected=$(readlink "/proc/$worker/ns/$ns") \
            || return 1

        [ "$actual" = "$expected" ] || return 1

        expected=$(readlink "/proc/1/ns/$ns") \
            || return 1

        [ "$actual" != "$expected" ] || return 1
    done

    grep -Fxq "0::/$group" \
        "/proc/$worker/cgroup" || return 1

    grep -Fxq "0::/$group/init.scope" \
        "/proc/$child/cgroup" || return 1

    [ "$(apn_process_starttime "$worker")" = \
      "$worker_start" ] || return 1

    [ "$(apn_process_starttime "$child")" = \
      "$child_start" ] || return 1

    return 0
}
