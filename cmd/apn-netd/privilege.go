package main

import (
	"context"
	"os"
	"os/exec"
	"time"
)

func privilegedCommand(ctx context.Context, command string) *exec.Cmd {
	var cmd *exec.Cmd

	if os.Geteuid() == 0 {
		cmd = exec.CommandContext(
			ctx, "/system/bin/sh", "-c", command,
		)
		cmd.Env = []string{
			"PATH=/system/bin:/system/xbin",
			"HOME=/data/adb/apatch-native",
			"LANG=C",
		}
	} else {
		cmd = exec.CommandContext(ctx, "su", "-c", command)
	}

	cmd.WaitDelay = 2 * time.Second
	return cmd
}
