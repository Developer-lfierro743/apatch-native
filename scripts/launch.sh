#!/system/bin/sh
set -eu

ROOTFS="$1"
TB=/system/bin/toybox

test "$$" = 1
test -x "$ROOTFS/bin/bash"

# Isolate mount propagation from Android init
"$TB" mount -o rprivate none /
"$TB" mount --bind "$ROOTFS" "$ROOTFS"
"$TB" mount -o remount,suid,dev,exec "$ROOTFS"

cd "$ROOTFS"
mkdir -p .oldroot
"$TB" pivot_root . .oldroot
cd /

exec /usr/bin/env -i \
    HOME=/root \
    TERM=xterm-256color \
    LANG=C.UTF-8 \
    PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    /bin/bash --noprofile --norc -c '
        set -e
        mount -t proc proc /proc

        # Completely detach Android root filesystem
        umount -i -l /.oldroot
        rmdir /.oldroot

        # Enable SUID binaries (sudo, su, ping, passwd) and device nodes
        mount -o remount,suid,dev,exec /

        mount -t sysfs -o ro,nosuid,nodev,noexec sysfs /sys
        mount -t tmpfs -o mode=755,nosuid,nodev tmpfs /run
        mount -t tmpfs -o mode=1777,nosuid,nodev tmpfs /tmp
        mount -t tmpfs -o mode=755,nosuid,noexec,size=16m tmpfs /dev

        mkdir -p /dev/pts /dev/shm

        mknod -m 666 /dev/null c 1 3
        mknod -m 666 /dev/zero c 1 5
        mknod -m 666 /dev/random c 1 8
        mknod -m 666 /dev/urandom c 1 9
        mknod -m 666 /dev/tty c 5 0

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
        hostname asl-native

        export container=asl
        export SYSTEMD_LOG_LEVEL=info
        export SYSTEMD_LOG_TARGET=console
        export SYSTEMD_LOG_COLOR=0

        echo "BOSTON_NATIVE_SYSTEMD_STARTING ($(date))"
        exec /sbin/init \
            --system \
            --unit=multi-user.target \
            --log-level=info \
            --log-target=console \
            --show-status=yes
    '
