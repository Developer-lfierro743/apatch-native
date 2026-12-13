#!/system/bin/sh
set -eu

ROOTFS="$1"
TB=/system/bin/toybox

test "$$" = 1
test -x "$ROOTFS/bin/bash"

"$TB" mount -o rprivate none /
echo BOSTON_PRIVATE_MOUNTS_OK

"$TB" mount --bind "$ROOTFS" "$ROOTFS"

cd "$ROOTFS"

mkdir -p .oldroot

"$TB" pivot_root . .oldroot

cd /

exec /usr/bin/env -i \
    HOME=/root \
    TERM=xterm \
    LANG=C \
    PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin \
    /bin/bash --noprofile --norc -c '
        set -e
        echo BOSTON_PIVOT_ROOT_OK

        echo "=== ROOT DIRECTORIES ==="
        ls -ld / /.oldroot || true

        mount -t proc proc /proc

        echo "=== ROOT MOUNTS ==="
        awk '\''$5 == "/" || $5 == "/.oldroot" {print}'\'' /proc/self/mountinfo

        echo "=== PID ==="
        echo "PID=$$"

        umount -i -l /.oldroot
        rmdir /.oldroot

        echo BOSTON_OLD_ROOT_DETACHED

        echo "=== UBUNTU ==="
        cat /etc/os-release

        echo "=== REMAINING ROOT MOUNTS ==="
        awk '\''$5 == "/" || $5 == "/.oldroot" {print}'\'' /proc/self/mountinfo

        test "$$" = 1

        echo BOSTON_NATIVE_ROOT_OK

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

        echo BOSTON_NATIVE_VFS_OK

        test -c /dev/null
        test -c /dev/ptmx

        printf "device test" > /dev/null
        head -c 16 /dev/urandom > /dev/null

        echo BOSTON_NATIVE_DEVICES_OK



        mkdir -p /sys/fs/cgroup
        mount -t cgroup2 -o rw,nosuid,nodev,noexec cgroup2 /sys/fs/cgroup

        echo "=== CONTAINER CGROUP ==="
        cat /proc/self/cgroup

        echo "=== CGROUP CONTROLLERS ==="
        cat /sys/fs/cgroup/cgroup.controllers

        mkdir /sys/fs/cgroup/asl-probe
        rmdir /sys/fs/cgroup/asl-probe

        echo BOSTON_CGROUP_WRITABLE_OK

        ip link set lo up
        hostname asl-native

        echo BOSTON_CONTAINER_INIT_OK


        echo BOSTON_SYSTEMD_PREPARATION_OK


        echo "=== SYSTEMD INHERITED SECCOMP ==="
        grep -E "^(NoNewPrivs|Seccomp|Seccomp_filters):" /proc/$$/status

        grep -Eq "^Seccomp_filters:[[:space:]]+0$" /proc/$$/status

        export container=asl
        export SYSTEMD_LOG_LEVEL=debug
        export SYSTEMD_LOG_TARGET=kmsg
        export SYSTEMD_LOG_COLOR=0


        echo BOSTON_NATIVE_SYSTEMD_STARTING

        exec /sbin/init             --system             --unit=multi-user.target             --log-level=debug             --log-target=kmsg             --show-status=yes

    '
