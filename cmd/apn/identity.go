package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var sshUserPattern = regexp.MustCompile(
	`^[a-z_][a-z0-9_-]{0,31}$`,
)

const sshIdentityReader = `
set -eu

CONF=/data/adb/apatch-native/config/native.conf

if [ ! -f "$CONF" ] || [ -L "$CONF" ]; then
    echo APN_CONFIG_MISSING >&2
    exit 1
fi

if [ "$(stat -c '%u:%g:%a' "$CONF")" != "0:0:600" ]; then
    echo APN_CONFIG_PERMISSIONS_REJECTED >&2
    exit 1
fi

awk '
    /^SSH_USER=/ {
        count++
        value=substr($0,10)
    }
    END {
        if (count != 1 || value == "")
            exit 1
        print value
    }
' "$CONF"
`

func configuredSSHUser() (string, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	output, err := exec.CommandContext(
		ctx, "su", "-c", sshIdentityReader,
	).Output()

	if ctx.Err() != nil {
		return "", fmt.Errorf(
			"SSH identity request: %w", ctx.Err(),
		)
	}

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			detail := strings.TrimSpace(
				string(exitErr.Stderr),
			)

			if detail != "" {
				return "", fmt.Errorf(
					"cannot load SSH identity: %s: %w",
					detail, err,
				)
			}
		}

		return "", fmt.Errorf(
			"cannot load configured SSH identity: %w",
			err,
		)
	}

	user := strings.TrimSuffix(string(output), "\n")

	if !sshUserPattern.MatchString(user) {
		return "", fmt.Errorf(
			"invalid configured SSH username",
		)
	}

	return user, nil
}

func configuredSSHTarget() (string, error) {
	user, err := configuredSSHUser()
	if err != nil {
		return "", err
	}

	return user + "@10.200.1.2", nil
}
