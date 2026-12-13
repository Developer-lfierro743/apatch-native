package main

import (
	"fmt"
	"strings"
)

const forwardingRequester = "apatch-native"

func acquireForwarding() error {
	out, err := rootCommand(
		"/system/bin/ndc ipfwd enable " +
			forwardingRequester,
	)
	if err != nil {
		return err
	}

	if !strings.Contains(out, "200 0") {
		return fmt.Errorf(
			"forwarding acquisition failed: %s", out,
		)
	}

	if err := verifyForwarding(); err != nil {
		if releaseErr := releaseForwarding(); releaseErr != nil {
			return fmt.Errorf(
				"%v; release failed: %v", err, releaseErr,
			)
		}
		return err
	}

	fmt.Println("APN_FORWARDING_ACQUIRED")
	return nil
}

func verifyForwarding() error {
	out, err := rootCommand(
		"/system/bin/cat /proc/sys/net/ipv4/ip_forward",
	)
	if err != nil {
		return err
	}

	if strings.TrimSpace(out) != "1" {
		return fmt.Errorf("IPv4 forwarding unavailable")
	}

	return nil
}

func releaseForwarding() error {
	out, err := rootCommand(
		"/system/bin/ndc ipfwd disable " +
			forwardingRequester,
	)
	if err != nil {
		return err
	}

	if !strings.Contains(out, "200 0") {
		return fmt.Errorf(
			"forwarding release failed: %s", out,
		)
	}

	fmt.Println("APN_FORWARDING_RELEASED")
	return nil
}
