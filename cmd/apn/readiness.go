package main

import (
	"context"
	"os/exec"
	"time"
)

func rootCheck(script string) bool {
	ctx, cancel := context.WithTimeout(
		lifecycleContext, 3*time.Second)
	defer cancel()

	return exec.CommandContext(
		ctx, "su", "-c", script,
	).Run() == nil
}

func containerActive() bool {
	return rootCheck(`
        grep -q '^populated 1$' \
        /sys/fs/cgroup/apatch-native/cgroup.events
    `)
}

func containerNetworkReady() bool {
	return rootCheck(`
        ip link show veth-ubuntu0 >/dev/null 2>&1
    `)
}

func containerInitReady() bool {
	return rootCheck(`
        CG=/sys/fs/cgroup/apatch-native

        [ -r "$CG/init.scope/cgroup.procs" ] || exit 1

        for pid in $(cat "$CG/init.scope/cgroup.procs"); do
            [ "$(cat "/proc/$pid/comm" 2>/dev/null)" = systemd ] || continue

            grep -Eq '^NSpid:.*[[:space:]]1$' \
                "/proc/$pid/status" && exit 0
        done

        exit 1
    `)
}
