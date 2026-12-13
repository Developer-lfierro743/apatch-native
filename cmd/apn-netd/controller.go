package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var validTable = regexp.MustCompile(
	`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,63}$`,
)

func rootCommand(command string) (string, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	out, err := exec.CommandContext(
		ctx, "su", "-c", command,
	).CombinedOutput()

	if err != nil {
		return string(out), fmt.Errorf(
			"%w: %s", err, out,
		)
	}

	return strings.TrimSpace(string(out)), nil
}

func reconcile() error {
	u, err := detectUplink()
	if err != nil {
		return err
	}

	if !validTable.MatchString(u.Table) {
		return fmt.Errorf("invalid routing table")
	}

	// Initial prototype supports physical Wi-Fi
	// and Qualcomm cellular interfaces only.
	if !strings.HasPrefix(u.Interface, "wlan") &&
		!strings.HasPrefix(u.Interface, "rmnet_data") {
		return fmt.Errorf(
			"unsupported uplink: %s", u.Interface,
		)
	}

	out, err := rootCommand(
		"ip -4 route get 1.1.1.1 " +
			"from 10.200.1.2 iif veth-ubuntu0",
	)

	if err == nil &&
		strings.Contains(out, "dev "+u.Interface+" ") &&
		strings.Contains(out, "table "+u.Table+" ") {
		return nil
	}

	fmt.Printf("Route mismatch: detected %s / %s\n",
		u.Interface, u.Table)

	return repairRoute(u)
}

func watch() {
	fmt.Println("APatch-Native network monitor started")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if err := reconcile(); err != nil {
			fmt.Println("Network:", err)
		}
		<-ticker.C
	}
}
