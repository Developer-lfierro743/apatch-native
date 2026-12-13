package main

import (
	"fmt"
	"strings"
)

func reconcileNetwork() error {
	u, err := detectUplink()
	if err != nil {
		return err
	}

	return reconcileUplink(u)
}

func reconcileUplink(u Uplink) error {
	if !validUplink.MatchString(u.Interface) {
		return fmt.Errorf("unsupported uplink: %s", u.Interface)
	}

	if err := blockForwarding(); err != nil {
		return err
	}

	if err := repairRoute(u); err != nil {
		return err
	}

	out, err := rootCommand(
		"/system/bin/ip -4 route get 1.1.1.1 " +
			"from 10.200.1.2 iif veth-ubuntu0",
	)
	if err != nil {
		return err
	}

	if !strings.Contains(" "+out+" ", " dev "+u.Interface+" ") {
		return fmt.Errorf("uplink verification failed")
	}

	fmt.Println("APN_ROUTE_VERIFIED:", u.Interface)

	for _, iface := range []string{
		"veth-ubuntu0", u.Interface,
	} {
		forwarding, err := rootCommand(
			"cat /proc/sys/net/ipv4/conf/" +
				iface + "/forwarding",
		)
		if err != nil {
			return err
		}

		if forwarding != "1" {
			return fmt.Errorf(
				"forwarding disabled on %s", iface,
			)
		}

		fmt.Println("Forwarding verified:", iface)
	}

	if err := checkNetworkPolicy(); err != nil {
		return err
	}
	if err := reconcileFirewall(u, false); err != nil {
		return err
	}
	fmt.Println("APN_NETWORK_RECONCILED")
	return nil
}
