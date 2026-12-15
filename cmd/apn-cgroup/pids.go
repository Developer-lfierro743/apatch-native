package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type PIDDelegation struct {
	Mount       string
	Device      uint64
	Available   bool
	HostEnabled bool
}

func containsController(value, name string) bool {
	for _, field := range strings.Fields(value) {
		if field == name {
			return true
		}
	}
	return false
}

func inspectPIDDelegation() (PIDDelegation, error) {
	var result PIDDelegation

	if err := verifyHostNamespaces(); err != nil {
		return result, err
	}

	d, err := discover()
	if err != nil {
		return result, err
	}

	if d.V2Mount == "" {
		return result, fmt.Errorf(
			"cgroup v2 hierarchy unavailable",
		)
	}

	device, err := validateFilesystem(d.V2Mount, 2)
	if err != nil {
		return result, err
	}

	result.Mount = d.V2Mount
	result.Device = device

	available, err := readControl(filepath.Join(
		result.Mount, "cgroup.controllers",
	))
	if err != nil {
		return result, err
	}

	enabled, err := readControl(filepath.Join(
		result.Mount, "cgroup.subtree_control",
	))
	if err != nil {
		return result, err
	}

	result.Available = containsController(
		available, "pids",
	)

	result.HostEnabled = containsController(
		enabled, "pids",
	)

	return result, nil
}

func runPIDInspection() error {
	state, err := inspectPIDDelegation()
	if err != nil {
		return err
	}

	fmt.Printf("Cgroup v2 mount: %s\n", state.Mount)
	fmt.Printf("Filesystem device: %d\n", state.Device)
	fmt.Printf("PID controller available: %t\n",
		state.Available)
	fmt.Printf("Host PID delegation enabled: %t\n",
		state.HostEnabled)

	if !state.Available {
		return fmt.Errorf("PID controller unavailable")
	}

	fmt.Println("APN_PID_INSPECTION_COMPLETE")
	return nil
}
