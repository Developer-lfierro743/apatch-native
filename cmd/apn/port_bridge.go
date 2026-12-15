package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const productionPortHelper = "/data/adb/modules/apatch_native/bin/apn-portctl"

func managedPortRequest(command string) (PortResponse, error) {
	if path := os.Getenv("APN_TEST_PORT_SOCKET"); path != "" {
		return portRequest(path, command)
	}

	var response PortResponse

	// Commands contain only validated ports,
	// IPv4 addresses and fixed protocol verbs.
	for _, c := range command {
		if !strings.ContainsRune(
			"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789:. ",
			c,
		) {
			return response, fmt.Errorf(
				"unsafe control command",
			)
		}
	}

	cmd := exec.Command(
		"su",
		"-c",
		productionPortHelper+" "+command,
	)

	cmd.Stderr = os.Stderr

	output, err := cmd.Output()

	if err != nil {
		return response, fmt.Errorf(
			"root control request failed; check status before retrying: %w",
			err,
		)
	}

	if err := json.Unmarshal(output, &response); err != nil {
		return response, fmt.Errorf(
			"operation outcome unknown: %w", err,
		)
	}

	return response, nil
}
