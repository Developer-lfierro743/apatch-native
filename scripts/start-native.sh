#!/system/bin/sh
set -eu
umask 077

BASE=/data/adb/apatch-native
ROOTFS=/data/adb/boston-seccomp-test/rootfs
MODDIR=/data/adb/modules/apatch_native
CG=/sys/fs/cgroup/apatch-native
TB=/system/bin/toybox

exec >>"$BASE/logs/ubuntu.log" 2>&1

test "$("$TB" id -u)" = 0
test "$(getenforce)" = Enforcing

grep -Eq '^Seccomp_filters:[[:space:]]+0$' /proc/$$/status
grep -Eq '^NoNewPrivs:[[:space:]]+0$' /proc/$$/status

test -x "$ROOTFS/sbin/init"
test -x "$MODDIR/scripts/launch.sh"

exec 8>"$BASE/runtime/ubuntu.lock"
"$TB" flock -n 8 || exit 1

if [ -e "$CG" ]; then
    echo APATCH_NATIVE_CGROUP_ALREADY_EXISTS
    exit 1
fi

mkdir "$CG"

cleanup() {
    if grep -qx "populated 0" "$CG/cgroup.events"; then
        find "$CG" -depth -type d -exec rmdir {} \;
        echo APATCH_NATIVE_CGROUP_CLEANED
    else
        echo APATCH_NATIVE_CGROUP_STILL_POPULATED
    fi
}

trap cleanup EXIT

echo "=== NATIVE UBUNTU START ==="
date

(
    echo 0 > "$CG/cgroup.procs"

    exec "$TB" unshare -m -p -u -i -n -C -f \
        /system/bin/sh \
        "$MODDIR/scripts/launch.sh" "$ROOTFS"
) 8>&- </dev/null &

WORKER=$!

echo "APATCH_NATIVE_WORKER_PID=$WORKER"

set +e
wait "$WORKER"
STATUS=$?
set -e

echo "APATCH_NATIVE_EXIT_STATUS=$STATUS"
exit "$STATUS"
