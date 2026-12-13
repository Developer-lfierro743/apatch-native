package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func blockForwarding() error {
	rules := `*filter
-F APN_FORWARD
-A APN_FORWARD -j DROP
COMMIT
`
	return restoreFirewall(rules, false)
}

func checkNetworkPolicy() error {
	out, err := rootCommand(
		"/system/bin/settings get secure always_on_vpn_app",
	)
	if err != nil {
		return err
	}

	if out != "null" && out != "" {
		return fmt.Errorf("always-on VPN configured")
	}

	out, err = rootCommand(
		"/system/bin/settings get secure always_on_vpn_lockdown",
	)
	if err != nil {
		return err
	}

	if out != "null" && out != "0" && out != "" {
		return fmt.Errorf("VPN lockdown configured")
	}

	out, err = rootCommand(
		"/system/bin/dumpsys connectivity",
	)
	if err != nil {
		return err
	}

	if strings.Contains(out, "TRANSPORT_VPN") ||
		strings.Contains(out, "VPN CONNECTED") {
		return fmt.Errorf("possible active VPN")
	}

	return nil
}

func automaticReconcile() error {
	if err := checkNetworkPolicy(); err != nil {
		return err
	}

	u, err := detectUplink()
	if err != nil {
		return err
	}

	if !validUplink.MatchString(u.Interface) {
		return fmt.Errorf("unsupported uplink")
	}

	for _, iface := range []string{
		"veth-ubuntu0", u.Interface,
	} {
		out, err := rootCommand(
			"cat /proc/sys/net/ipv4/conf/" +
				iface + "/forwarding",
		)
		if err != nil {
			return err
		}

		if out != "1" {
			return fmt.Errorf(
				"forwarding unavailable: %s", iface,
			)
		}
	}

	if firewallHealthy(u) && routeHealthy(u) {
		return nil
	}

	fmt.Println("Network change detected:", u.Interface)
	return reconcileNetwork()
}

func automaticWatch() {
	fmt.Println("APN automatic network monitor started")

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		if err := automaticReconcile(); err != nil {
			fmt.Println("Network suspended:", err)

			if err := blockForwarding(); err != nil {
				fmt.Println("CRITICAL: firewall block failed:", err)
				return
			}
		}

		select {
		case <-signals:
			if err := blockForwarding(); err != nil {
				fmt.Println("Firewall cleanup failed:", err)
			}
			fmt.Println("APN monitor stopped")
			return
		case <-ticker.C:
		}
	}
}
