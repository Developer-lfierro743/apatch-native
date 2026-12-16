#!/system/bin/sh

apn_bootstrap_wait() {
    local dir="$1"
    local token="$2"
    local attempts=0
    local received

    case "$dir" in
        /data/adb/apatch-native/runtime/bootstrap.*) ;;
        *) return 1 ;;
    esac

    case "$token" in
        ''|*[!a-f0-9]*) return 1 ;;
    esac

    [ "${#token}" -eq 32 ] || return 1
    [ -d "$dir" ] || return 1
    [ ! -L "$dir" ] || return 1

    [ "$(stat -c '%u:%g:%a' "$dir")" = \
      "0:0:700" ] || return 1

    [ ! -e "$dir/ready" ] || return 1
    [ ! -e "$dir/release" ] || return 1

    printf '%s\n' "$token" > "$dir/ready.tmp" || return 1
    mv "$dir/ready.tmp" "$dir/ready" || return 1

    echo APN_BOOTSTRAP_BARRIER_READY

    while [ "$attempts" -lt 30 ]; do
        if [ -f "$dir/release" ]; then
            [ ! -L "$dir/release" ] || return 1

            IFS= read -r received < "$dir/release" \
                || return 1

            [ "$received" = "$token" ] || return 1

            echo APN_BOOTSTRAP_BARRIER_RELEASED
            return 0
        fi

        attempts=$((attempts + 1))
        sleep 1 || return 1
    done

    echo APN_BOOTSTRAP_BARRIER_TIMEOUT >&2
    return 1
}
