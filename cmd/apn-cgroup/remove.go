package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func verifyEmptyGroup(path string) error {
	for _, name := range []string{
		"cgroup.procs",
		"tasks",
	} {
		members, err := readControl(
			filepath.Join(path, name),
		)
		if err != nil {
			return err
		}

		if members != "" {
			return fmt.Errorf(
				"resource group populated: %s",
				path,
			)
		}
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			return fmt.Errorf(
				"nested resource group exists: %s",
				filepath.Join(path, entry.Name()),
			)
		}
	}

	return nil
}

func removePersistentGroups() (resultErr error) {
	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr, lock.Close(),
		)
	}()

	state, err := verifyReadyOwnership()
	if err != nil {
		return err
	}

	d, err := discover()
	if err != nil {
		return err
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return err
	}

	byID := make(map[int]Hierarchy)

	for _, h := range hierarchies {
		byID[h.ID] = h
	}

	// Validate every group before modifying anything.
	for _, group := range state.Groups {
		h, exists := byID[group.Hierarchy]
		if !exists {
			return fmt.Errorf(
				"missing hierarchy %d",
				group.Hierarchy,
			)
		}

		if err := verifyOwnedGroup(h, group); err != nil {
			return err
		}

		if err := verifyEmptyGroup(group.Path); err != nil {
			return err
		}

		fmt.Printf("REMOVAL PREFLIGHT: %s\n",
			group.Path)
	}

	state.State = "removing"

	if err := commitOwnershipState(state); err != nil {
		return err
	}

	fmt.Println("REMOVAL TRANSACTION STARTED")

	if err := transactionFault("remove-after-phase-change"); err != nil {
		return err
	}

	// Remove in reverse creation order.
	for len(state.Groups) > 0 {
		i := len(state.Groups) - 1
		group := state.Groups[i]

		h, exists := byID[group.Hierarchy]
		if !exists {
			return fmt.Errorf("missing hierarchy")
		}

		// Revalidate immediately before removal.
		if err := verifyOwnedGroup(h, group); err != nil {
			return err
		}

		if err := verifyEmptyGroup(group.Path); err != nil {
			return err
		}

		// Never recursively delete a cgroup.
		if err := syscall.Rmdir(group.Path); err != nil {
			return fmt.Errorf(
				"remove %s: %w",
				group.Path, err,
			)
		}

		if err := transactionFault("remove-before-group-record"); err != nil {
			return err
		}

		state.Groups = state.Groups[:i]

		if err := commitOwnershipState(state); err != nil {
			return err
		}

		fmt.Printf("REMOVED: %s\n", group.Path)
	}

	if err := transactionFault("remove-before-manifest-delete"); err != nil {
		return err
	}

	if err := os.Remove(resourceStatePath); err != nil {
		return err
	}

	if err := syncResourceDirectory(); err != nil {
		return err
	}

	fmt.Println("REMOVAL TRANSACTION COMMITTED")
	fmt.Println("APN_PERSISTENT_GROUPS_REMOVED")

	return nil
}
