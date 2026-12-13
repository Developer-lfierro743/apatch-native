package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

type Uplink struct {
	Interface string
	Gateway   string
	Source    string
	Table     string
}

func detectUplink() (Uplink, error) {
	var u Uplink
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	out, err := privilegedCommand(ctx, "/system/bin/ip -4 route get 1.1.1.1").CombinedOutput()

	if err != nil {
		return u, fmt.Errorf("route detection: %w: %s", err, out)
	}

	fields := strings.Fields(string(out))

	for i := 0; i+1 < len(fields); i++ {
		switch fields[i] {
		case "dev":
			u.Interface = fields[i+1]
		case "via":
			u.Gateway = fields[i+1]
		case "src":
			u.Source = fields[i+1]
		case "table":
			u.Table = fields[i+1]
		}
	}

	if u.Interface == "" ||
		u.Interface == "lo" ||
		u.Interface == "dummy0" ||
		u.Interface == "veth-ubuntu0" {
		return u, fmt.Errorf("no usable uplink detected")
	}

	if u.Table == "" {
		u.Table = "main"
	}

	return u, nil
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "auto" {
		automaticWatch()
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "reconcile-once" {
		if err := reconcileNetwork(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) == 2 &&
		(os.Args[1] == "firewall-test" ||
			os.Args[1] == "firewall-apply") {
		u, err := detectUplink()
		if err == nil {
			err = reconcileFirewall(u, os.Args[1] == "firewall-test")
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) == 2 && os.Args[1] == "watch" {
		watch()
		return
	}

	u, err := detectUplink()
	if err != nil {
		fmt.Fprintln(os.Stderr, "apn-netd:", err)
		os.Exit(1)
	}

	fmt.Println("=== APatch-Native Network Detection ===")
	fmt.Println("Interface:", u.Interface)
	fmt.Println("Gateway:  ", u.Gateway)
	fmt.Println("Source:   ", u.Source)
	fmt.Println("Table:    ", u.Table)
}
