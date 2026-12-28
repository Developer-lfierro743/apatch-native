package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func usage() {
	fmt.Println("APatch Native Resource Manager")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  apn-cgroup discover")
	fmt.Println("  apn-cgroup discover --json")
	fmt.Println("  apn-cgroup check")
	fmt.Println("  apn-cgroup check --json")
	fmt.Println("  apn-cgroup validate")
	fmt.Println("  apn-cgroup pids-inspect")
	if resourceBuildMode == "production" {
		fmt.Println("  apn-cgroup pids-activate --authorize-host")
	}
	fmt.Println("  apn-cgroup probe-groups")
	fmt.Println("  apn-cgroup probe-workload")
	fmt.Println("  apn-cgroup create")
	fmt.Println("  apn-cgroup verify")
	fmt.Println("  apn-cgroup remove")
	fmt.Println("  apn-cgroup inspect")
	if resourceBuildMode == "production" {
		fmt.Println("  apn-cgroup reconcile-boot")
	}

	fmt.Println("  apn-cgroup memory-configure RAM_BYTES RAM_SWAP_BYTES")
	fmt.Println("  apn-cgroup memory-exec RAM_BYTES RAM_SWAP_BYTES COMMAND ARGS...")

	if resourceBuildMode == "experimental" {
		fmt.Println("  apn-cgroup fault-cleanup")
		fmt.Println("  apn-cgroup pids-probe")
	}

	fmt.Println("  apn-cgroup help")
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" {
		usage()
		return nil
	}

	if args[0] == "_stress-worker" {
		if len(args) != 1 {
			return fmt.Errorf("invalid worker arguments")
		}

		return stressWorker()
	}

	if args[0] == "fault-cleanup" {
		if resourceBuildMode != "experimental" {
			return fmt.Errorf("experimental cleanup unavailable")
		}

		if len(args) != 1 {
			return fmt.Errorf("invalid experimental cleanup arguments")
		}

		return runExperimentalCleanup()
	}

	if args[0] == "memory-configure" {
		if len(args) != 3 {
			return fmt.Errorf("invalid memory configuration arguments")
		}
		return configureOwnedMemory(args[1], args[2])
	}

	if args[0] == "memory-exec" {
		if len(args) < 2 {
			return fmt.Errorf("missing memory executable")
		}
		return execOwnedMemory(args[1:])
	}

	if args[0] == "reconcile-boot" {
		if len(args) != 1 {
			return fmt.Errorf("invalid recovery arguments")
		}
		return reconcileResourceBoot()
	}

	if args[0] == "inspect" {
		if len(args) != 1 {
			return fmt.Errorf("invalid inspection arguments")
		}

		return inspectResourceState()
	}

	if args[0] == "remove" {
		if len(args) != 1 {
			return fmt.Errorf("invalid removal arguments")
		}

		return removePersistentGroups()
	}

	if args[0] == "verify" {
		if len(args) != 1 {
			return fmt.Errorf("invalid verification arguments")
		}

		return runOwnershipVerification()
	}

	if args[0] == "create" {
		if len(args) != 1 {
			return fmt.Errorf("invalid creation arguments")
		}

		return createPersistentGroups()
	}

	if args[0] == "probe-state" {
		if len(args) != 1 {
			return fmt.Errorf("invalid state probe arguments")
		}

		if err := probeResourceState(); err != nil {
			return err
		}

		fmt.Println("APN_STATE_PROBE_COMPLETE")
		return nil
	}

	if args[0] == "probe-lock" {
		if len(args) != 1 {
			return fmt.Errorf("invalid lock probe arguments")
		}

		return probeResourceLock()
	}

	if args[0] == "probe-workload" {
		if len(args) != 1 {
			return fmt.Errorf("invalid workload arguments")
		}

		if err := probeGroups(0, true); err != nil {
			return err
		}

		fmt.Println("APN_WORKLOAD_PROBE_COMPLETE")
		return nil
	}

	if args[0] == "probe-groups" {
		failAfter := 0

		switch {
		case len(args) == 1:
		case len(args) == 2 && args[1] == "--test-rollback":
			failAfter = 3
		default:
			return fmt.Errorf("invalid probe arguments")
		}

		if err := probeGroups(failAfter, false); err != nil {
			return err
		}

		fmt.Println("APN_GROUP_PROBE_COMPLETE")
		return nil
	}

	if args[0] == "pids-probe" {
		if resourceBuildMode != "experimental" {
			return fmt.Errorf("experimental PID probe unavailable")
		}

		if len(args) != 1 {
			return fmt.Errorf("invalid PID probe arguments")
		}

		if err := probePIDPersistence(); err != nil {
			return err
		}

		fmt.Println("APN_PID_PERSISTENCE_PROBE_COMPLETE")
		return nil
	}

	if args[0] == "pids-activate" {
		if resourceBuildMode != "production" {
			return fmt.Errorf("host PID activation requires production build")
		}

		if len(args) != 2 || args[1] != "--authorize-host" {
			return fmt.Errorf("explicit --authorize-host required")
		}

		return activatePIDDelegation(true)
	}

	if args[0] == "pids-inspect" {
		if len(args) != 1 {
			return fmt.Errorf("invalid PID inspection arguments")
		}
		return runPIDInspection()
	}

	if args[0] == "validate" {
		return runValidate(args[1:])
	}

	if args[0] == "check" {
		return runCheck(args[1:])
	}

	if args[0] != "discover" {
		return fmt.Errorf("unknown command: %s", args[0])
	}

	jsonOutput := false

	switch {
	case len(args) == 1:
	case len(args) == 2 && args[1] == "--json":
		jsonOutput = true
	default:
		return fmt.Errorf("invalid discovery arguments")
	}

	result, err := discover()
	if err != nil {
		return err
	}

	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	fmt.Println("APatch Native Resource Manager")
	fmt.Println()
	fmt.Printf("Backend: %s\n", result.Mode)
	fmt.Printf("Cgroup v2 mount: %s\n", result.V2Mount)
	fmt.Printf("Cgroup v2 controllers: %s\n",
		strings.Join(result.V2Controllers, ", "))

	fmt.Println()
	fmt.Printf("%-14s %-9s %-9s %s\n",
		"CONTROLLER", "VERSION", "ENABLED", "MOUNT")

	for _, c := range result.Controllers {
		version := "unassigned"

		if c.Version != 0 {
			version = fmt.Sprintf("v%d", c.Version)
		}

		enabled := "no"
		if c.Enabled {
			enabled = "yes"
		}

		mount := c.Mount
		if mount == "" {
			mount = "-"
		}

		fmt.Printf("%-14s %-9s %-9s %s\n",
			c.Name, version, enabled, mount)
	}

	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "apn-cgroup:", err)
		os.Exit(1)
	}
}
