#!/system/bin/sh
set -eu

ROOTFS="$1"
TB=/system/bin/toybox

test "$$" = 1
test -x "$ROOTFS/bin/bash"

# Enter the systemd scope before spawning bootstrap helpers.
BOOTSTRAP_DIR="$2"
BOOTSTRAP_TOKEN="$3"

echo 0 > /sys/fs/cgroup/apatch-native/init.scope/cgroup.procs

echo APN_BOOTSTRAP_SCOPE_ENTERED

. /data/adb/modules/apatch_native/scripts/bootstrap-barrier.sh

apn_bootstrap_wait "$BOOTSTRAP_DIR" "$BOOTSTRAP_TOKEN" || exit 1

unset BOOTSTRAP_DIR BOOTSTRAP_TOKEN

# Isolate mount propagation from Android init
"$TB" mount -o rprivate none /
"$TB" mount --bind "$ROOTFS" "$ROOTFS"
"$TB" mount -o remount,suid,dev,exec "$ROOTFS"

. /data/adb/modules/apatch_native/scripts/storage.sh
apn_storage_prepare

# Optional device exposure from protected host configuration.
APN_ENABLE_TUN=0
APN_ENABLE_GPU=0
APN_ENABLE_X11=0
DEVICE_CONFIG=/data/adb/apatch-native/config/devices.conf

if [ -f "$DEVICE_CONFIG" ] && [ ! -L "$DEVICE_CONFIG" ]; then
    if "$TB" grep -qx "TUN=1" "$DEVICE_CONFIG"; then
        APN_ENABLE_TUN=1
    fi
    if "$TB" grep -qx "GPU=1" "$DEVICE_CONFIG"; then
        APN_ENABLE_GPU=1
    fi
    if "$TB" grep -qx "X11=1" "$DEVICE_CONFIG"; then
        APN_ENABLE_X11=1
    fi
fi

cd "$ROOTFS"
mkdir -p .oldroot
"$TB" pivot_root . .oldroot
cd /

exec /usr/bin/env -i \
    APN_ENABLE_GPU="$APN_ENABLE_GPU" \
    APN_ENABLE_X11="$APN_ENABLE_X11" \
    APN_ENABLE_TUN="$APN_ENABLE_TUN" \
    APN_STORAGE_ENTRIES="$APN_STORAGE_ENTRIES" \
    APN_FUSE_MAJOR="$APN_FUSE_MAJOR" \
    APN_FUSE_MINOR="$APN_FUSE_MINOR" \
    HOME=/root \
    TERM=xterm-256color \
    LANG=C.UTF-8 \
    PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    /bin/bash --noprofile --norc -c '
        set -e
        mount -t proc proc /proc


        # Enable SUID binaries (sudo, su, ping, passwd) and device nodes
        mount -o remount,suid,dev,exec /

        mount -t sysfs -o ro,nosuid,nodev,noexec sysfs /sys
        mount -t tmpfs -o mode=755,nosuid,nodev tmpfs /run
        mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /tmp
        mount -t tmpfs -o mode=755,nosuid,noexec,size=16m tmpfs /dev

        # Optional shared Adreno GPU access.
        if [ "$APN_ENABLE_GPU" = 1 ]; then
            if [ -c /.oldroot/dev/kgsl-3d0 ]; then
                touch /dev/kgsl-3d0

                if mount -i --bind /.oldroot/dev/kgsl-3d0 /dev/kgsl-3d0; then
                    echo APN_SHARED_GPU_READY
                else
                    rm -f /dev/kgsl-3d0
                    echo APN_SHARED_GPU_BIND_FAILED
                fi
            else
                echo APN_SHARED_GPU_UNAVAILABLE
            fi
        fi

        # Optional shared DMA-BUF system heap.
        if [ "$APN_ENABLE_GPU" = 1 ]; then
            if [ -c /.oldroot/dev/dma_heap/system ]; then
                mkdir -p -m 755 /dev/dma_heap
                touch /dev/dma_heap/system

                if mount -i --bind /.oldroot/dev/dma_heap/system /dev/dma_heap/system; then
                    echo APN_DMA_HEAP_READY
                else
                    rm -f /dev/dma_heap/system
                    echo APN_DMA_HEAP_BIND_FAILED
                fi
            else
                echo APN_DMA_HEAP_UNAVAILABLE
            fi
        fi

        # Optional Termux:X11 socket integration.
        if [ "$APN_ENABLE_X11" = 1 ]; then
            X11_SOURCE=/.oldroot/data/data/com.termux/files/usr/tmp/.X11-unix/X1
            X11_TARGET=/tmp/.X11-unix/X1

            if [ -S "$X11_SOURCE" ]; then
                mkdir -p /tmp/.X11-unix
                chmod 1777 /tmp/.X11-unix
                touch "$X11_TARGET"

                if mount -i --bind "$X11_SOURCE" "$X11_TARGET"; then
                    echo APN_X11_SOCKET_READY
                else
                    rm -f "$X11_TARGET"
                    echo APN_X11_SOCKET_BIND_FAILED
                fi
            else
                echo APN_X11_SOCKET_UNAVAILABLE
            fi
        fi

        # Completely detach Android root filesystem.
        umount -i -l /.oldroot
        rmdir /.oldroot

        mkdir -p /dev/pts /dev/shm

        mknod -m 666 /dev/null c 1 3
        mknod -m 666 /dev/zero c 1 5
        mknod -m 666 /dev/random c 1 8
        mknod -m 666 /dev/urandom c 1 9
        mknod -m 666 /dev/tty c 5 0

        # Standard Linux full device for OCI runtimes.
        mknod -m 666 /dev/full c 1 7

        # TUN/TAP support for rootless OCI networking.
        if [ "$APN_ENABLE_TUN" = 1 ] && [ -r /sys/class/misc/tun/dev ]; then
            tun_dev=$(cat /sys/class/misc/tun/dev)
            if [[ "$tun_dev" =~ ^[0-9]+:[0-9]+$ ]]; then
                mkdir -p /dev/net
                chmod 0755 /dev/net
                if mknod -m 666 /dev/net/tun c "${tun_dev%:*}" "${tun_dev#*:}"; then
                    echo APN_TUN_DEVICE_READY
                else
                    echo APN_TUN_DEVICE_FAILED
                fi
            fi
        fi

        # Runtime-only units: generated from protected host configuration.
        if [ -n "$APN_STORAGE_ENTRIES" ]; then
            if mknod -m 600 /dev/fuse c "$APN_FUSE_MAJOR" "$APN_FUSE_MINOR"; then
                mkdir -p /run/systemd/system/multi-user.target.wants
                chmod 0755 /run/systemd /run/systemd/system /run/systemd/system/multi-user.target.wants
                for entry in $APN_STORAGE_ENTRIES; do
                    name=${entry%%:*}
                    ids=${entry#*:}
                    uid=${ids%%:*}
                    gid=${ids#*:}
                    unit=apn-storage-managed-$name.service
                    # Do not compete with an enabled legacy prototype unit.
                    if [ -e /etc/systemd/system/multi-user.target.wants/apn-storage@$name.service ]; then
                        echo "APN_STORAGE_LEGACY_UNIT_PRESENT: $name"
                        continue
                    fi
                    if [ -L /mnt/shared ] || [ -L /mnt/shared/$name ]; then
                        echo APN_STORAGE_SYMLINK_REJECTED
                        continue
                    fi
                    mkdir -p /mnt/shared/$name
                    cat > /run/systemd/system/$unit <<UNIT
[Unit]
Description=APatch-Native shared storage ($name)
After=local-fs.target
ConditionPathIsMountPoint=/mnt/android/$name
ConditionPathExists=/dev/fuse
[Service]
Type=simple
ExecStart=/usr/bin/bindfs -f --force-user=$uid --force-group=$gid --perms=u=rwX,go= -o allow_other,default_permissions,nosuid,nodev,noexec /mnt/android/$name /mnt/shared/$name
ExecStop=/usr/bin/umount /mnt/shared/$name
TimeoutStopSec=30
Restart=no
UNIT
                    chmod 0644 /run/systemd/system/$unit
                    ln -s ../$unit /run/systemd/system/multi-user.target.wants/$unit
                done
            else
                echo APN_STORAGE_FUSE_DEVICE_FAILED
            fi
        fi

        mount -t devpts -o newinstance,ptmxmode=0666,mode=0620,gid=5,nosuid,noexec devpts /dev/pts
        mount -t tmpfs -o mode=1777,nosuid,nodev,noexec,size=64m tmpfs /dev/shm

        ln -s pts/ptmx /dev/ptmx
        ln -s /proc/self/fd /dev/fd
        ln -s /proc/self/fd/0 /dev/stdin
        ln -s /proc/self/fd/1 /dev/stdout
        ln -s /proc/self/fd/2 /dev/stderr

        # Private Cgroup v2 namespace for systemd PID 1
        mkdir -p /sys/fs/cgroup
        mount -t cgroup2 -o rw,nosuid,nodev,noexec cgroup2 /sys/fs/cgroup

        ip link set lo up
        hostname apatch-native

        export container=apatch-native
        export SYSTEMD_LOG_LEVEL=info
        export SYSTEMD_LOG_TARGET=console
        export SYSTEMD_LOG_COLOR=0

        echo "APATCH_NATIVE_SYSTEMD_STARTING ($(date))"
        exec /sbin/init \
            --system \
            --unit=multi-user.target \
            --log-level=info \
            --log-target=console \
            --show-status=yes
    '
