# Sourced by launch.sh after mount propagation is private.
APN_STORAGE_CONFIG=/data/adb/apatch-native/config/storage.conf
APN_STORAGE_ENTRIES=
APN_FUSE_MAJOR=
APN_FUSE_MINOR=
apn_storage_prepare() {
    [ -f "$APN_STORAGE_CONFIG" ] || return 0
    [ -x "$ROOTFS/usr/bin/bindfs" ] || { echo APN_STORAGE_BINDFS_MISSING; return 0; }
    IFS=: read -r major minor < /sys/class/misc/fuse/dev || return 0
    case "$major:$minor" in *[!0-9:]*|:*|*:) return 0;; esac
    APN_FUSE_MAJOR=$major
    APN_FUSE_MINOR=$minor
    while read -r source uid gid extra; do
        case "$source" in ''|\#*) continue;; Download) name=downloads;; Documents) name=documents;; *) echo APN_STORAGE_INVALID_SOURCE; continue;; esac
        case "$uid" in ''|0*|*[!0-9]*) continue;; esac
        case "$gid" in ''|0*|*[!0-9]*) continue;; esac
        [ -z "$extra" ] || continue
        case " $APN_STORAGE_ENTRIES " in *" $name:"*) continue;; esac
        src=/storage/emulated/0/$source
        dst=$ROOTFS/mnt/android/$name
        [ -d "$src" ] || { echo "APN_STORAGE_UNAVAILABLE: $source"; continue; }
        for path in "$ROOTFS/mnt" "$ROOTFS/mnt/android" "$dst"; do
            [ ! -L "$path" ] || { echo APN_STORAGE_SYMLINK_REJECTED; return 0; }
        done
        mkdir -p "$dst" || continue
        "$TB" mount --bind "$src" "$dst" || continue
        if ! "$TB" mount -o remount,bind,rw,nosuid,nodev,noexec "$dst"; then
            "$TB" umount "$dst" || return 1
            continue
        fi
        APN_STORAGE_ENTRIES="$APN_STORAGE_ENTRIES $name:$uid:$gid"
        echo "APN_STORAGE_BOUND: $name"
    done < "$APN_STORAGE_CONFIG"
}
