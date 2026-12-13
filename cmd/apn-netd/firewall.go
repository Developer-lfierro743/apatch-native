package main

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var validUplink = regexp.MustCompile(
	`^(wlan[0-9]+|rmnet_data[0-9]+)$`,
)

func firewallRules(u Uplink) (string, error) {
	if !validUplink.MatchString(u.Interface) {
		return "", fmt.Errorf(
			"unsupported uplink: %s", u.Interface,
		)
	}

	rules := fmt.Sprintf(`*filter
-F APN_FORWARD
-A APN_FORWARD -i veth-ubuntu0 -o %[1]s -s 10.200.1.2/32 -m conntrack --ctstate NEW,ESTABLISHED,RELATED -j ACCEPT
-A APN_FORWARD -i %[1]s -o veth-ubuntu0 -d 10.200.1.2/32 -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
-A APN_FORWARD -j DROP
COMMIT
*nat
-F APN_NAT
-A APN_NAT -s 10.200.1.2/32 -o %[1]s -j MASQUERADE
COMMIT
`, u.Interface)

	return rules, nil
}

func restoreFirewall(rules string, test bool) error {
	ctx, cancel := context.WithTimeout(
		context.Background(), 8*time.Second,
	)
	defer cancel()

	command := "/system/bin/iptables-restore --noflush --wait=3"

	if test {
		command += " --test"
	}

	cmd := exec.CommandContext(ctx, "su", "-c", command)
	cmd.Stdin = strings.NewReader(rules)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"firewall restore: %w: %s", err, out,
		)
	}

	return nil
}

func reconcileFirewall(u Uplink, test bool) error {
	rules, err := firewallRules(u)
	if err != nil {
		return err
	}

	if err := restoreFirewall(rules, true); err != nil {
		return err
	}

	if test {
		fmt.Println("APN_FIREWALL_VALIDATION_OK")
		return nil
	}

	if err := restoreFirewall(rules, false); err != nil {
		return err
	}

	fmt.Println("Firewall updated:", u.Interface)
	return nil
}
