package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func ownedMemoryGroup() (OwnedGroup, error) {
	state, err := verifyReadyOwnership()
	if err != nil {
		return OwnedGroup{}, err
	}

	var result OwnedGroup
	count := 0

	for _, group := range state.Groups {
		for _, controller := range group.Controllers {
			if controller == "memory" {
				result = group
				count++
			}
		}
	}

	if count != 1 {
		return OwnedGroup{}, fmt.Errorf(
			"expected exactly one owned memory group",
		)
	}

	return result, nil
}

func parseMemoryBudget(ramArg, combinedArg string) (uint64, uint64, error) {
	ram, err := strconv.ParseUint(ramArg, 10, 64)
	if err != nil {
		return 0, 0, err
	}

	combined, err := strconv.ParseUint(combinedArg, 10, 64)
	if err != nil {
		return 0, 0, err
	}

	page := uint64(os.Getpagesize())

	if ram < 64*1024*1024 ||
		combined < ram ||
		combined > 1<<62 ||
		ram%page != 0 ||
		combined%page != 0 {
		return 0, 0, fmt.Errorf("invalid memory budget")
	}

	return ram, combined, nil
}

func setVerifiedMemoryControl(path, name, value string) error {
	control := filepath.Join(path, name)

	if err := writeControl(control, value); err != nil {
		return err
	}

	actual, err := readControl(control)
	if err != nil {
		return err
	}

	if actual != value {
		return fmt.Errorf(
			"%s mismatch: expected=%s actual=%s",
			name, value, actual,
		)
	}

	fmt.Printf("MEMORY VERIFIED: %s=%s\n", name, actual)
	return nil
}

func configureOwnedMemory(ramArg, combinedArg string) (resultErr error) {
	ram, combined, err := parseMemoryBudget(ramArg, combinedArg)
	if err != nil {
		return err
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(resultErr, lock.Close())
	}()

	group, err := ownedMemoryGroup()
	if err != nil {
		return err
	}

	if err := verifyEmptyGroup(group.Path); err != nil {
		return err
	}

	current, err := readControl(
		filepath.Join(group.Path, "memory.limit_in_bytes"),
	)
	if err != nil {
		return err
	}

	currentRAM, err := strconv.ParseUint(current, 10, 64)
	if err != nil {
		return err
	}

	if err := setVerifiedMemoryControl(
		group.Path, "memory.use_hierarchy", "1",
	); err != nil {
		return err
	}

	ramValue := strconv.FormatUint(ram, 10)
	combinedValue := strconv.FormatUint(combined, 10)

	// Preserve the kernel requirement that memsw >= RAM.
	if ram > currentRAM {
		if err := setVerifiedMemoryControl(
			group.Path, "memory.memsw.limit_in_bytes", combinedValue,
		); err != nil {
			return err
		}
		if err := setVerifiedMemoryControl(
			group.Path, "memory.limit_in_bytes", ramValue,
		); err != nil {
			return err
		}
	} else {
		if err := setVerifiedMemoryControl(
			group.Path, "memory.limit_in_bytes", ramValue,
		); err != nil {
			return err
		}
		if err := setVerifiedMemoryControl(
			group.Path, "memory.memsw.limit_in_bytes", combinedValue,
		); err != nil {
			return err
		}
	}

	fmt.Println("APN_MEMORY_CONFIGURATION_VERIFIED")
	return nil
}

func verifyMemoryMembership() error {
	data, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return err
	}

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.SplitN(line, ":", 3)
		if len(fields) != 3 {
			continue
		}

		for _, controller := range strings.Split(fields[1], ",") {
			if controller == "memory" &&
				fields[2] == "/"+resourceGroupName {
				return nil
			}
		}
	}

	return fmt.Errorf("memory membership verification failed")
}

func execOwnedMemory(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("memory budget and executable required")
	}

	ram, combined, err := parseMemoryBudget(args[0], args[1])
	if err != nil {
		return err
	}

	args = args[2:]

	if len(args) == 0 ||
		!filepath.IsAbs(args[0]) ||
		filepath.Clean(args[0]) != args[0] {
		return fmt.Errorf("absolute executable path required")
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	group, err := ownedMemoryGroup()
	if err != nil {
		return errors.Join(err, lock.Close())
	}

	hierarchy, err := readControl(
		filepath.Join(group.Path, "memory.use_hierarchy"),
	)
	if err != nil {
		return errors.Join(err, lock.Close())
	}

	if hierarchy != "1" {
		return errors.Join(
			fmt.Errorf("memory hierarchy not configured"),
			lock.Close(),
		)
	}

	if err := verifyEmptyGroup(group.Path); err != nil {
		return errors.Join(err, lock.Close())
	}

	for name, expected := range map[string]string{
		"memory.limit_in_bytes":       strconv.FormatUint(ram, 10),
		"memory.memsw.limit_in_bytes": strconv.FormatUint(combined, 10),
	} {
		actual, err := readControl(filepath.Join(group.Path, name))
		if err != nil {
			return errors.Join(err, lock.Close())
		}
		if actual != expected {
			return errors.Join(
				fmt.Errorf("memory budget mismatch: %s", name),
				lock.Close(),
			)
		}
	}

	if err := writeControl(
		filepath.Join(group.Path, "cgroup.procs"), "0",
	); err != nil {
		return errors.Join(err, lock.Close())
	}

	if err := verifyMemoryMembership(); err != nil {
		return errors.Join(err, lock.Close())
	}

	if err := lock.Close(); err != nil {
		return err
	}

	fmt.Println("APN_MEMORY_MEMBERSHIP_VERIFIED")

	return syscall.Exec(args[0], args, os.Environ())
}
