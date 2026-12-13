package main

import (
	"fmt"
	"strings"
)

func firewallHealthy(u Uplink) bool {
	filter, err := rootCommand(
		"/system/bin/iptables -S APN_FORWARD",
	)
	if err != nil {
		return false
	}

	expected := fmt.Sprintf(`-N APN_FORWARD
-A APN_FORWARD -s 10.200.1.2/32 -i veth-ubuntu0 -o %[1]s -m conntrack --ctstate NEW,RELATED,ESTABLISHED -j ACCEPT
-A APN_FORWARD -d 10.200.1.2/32 -i %[1]s -o veth-ubuntu0 -m conntrack --ctstate RELATED,ESTABLISHED -j ACCEPT
-A APN_FORWARD -j DROP`, u.Interface)

	if strings.TrimSpace(filter) != expected {
		return false
	}

	nat, err := rootCommand(
		"/system/bin/iptables -t nat -S APN_NAT",
	)
	if err != nil {
		return false
	}

	expectedNAT := fmt.Sprintf(`-N APN_NAT
-A APN_NAT -s 10.200.1.2/32 -o %s -j MASQUERADE`,
		u.Interface)

	return strings.TrimSpace(nat) == expectedNAT
}

func routeHealthy(u Uplink) bool {
	out, err := rootCommand(
		"/system/bin/ip -4 route get 1.1.1.1 " +
			"from 10.200.1.2 iif veth-ubuntu0",
	)

	return err == nil &&
		strings.Contains(
			" "+out+" ",
			" dev "+u.Interface+" ",
		)
}
