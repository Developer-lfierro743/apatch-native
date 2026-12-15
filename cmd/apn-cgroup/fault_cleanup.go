//go:build apn_faulttest

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func cleanupExperimentalResources() (resultErr error) {
	if resourceBuildMode != "experimental" ||
		resourceGroupName != "apn-faulttest" {
		return fmt.Errorf("experimental build required")
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(resultErr, lock.Close())
	}()

	if err := verifyHostNamespaces(); err != nil {
		return err
	}

	d, err := discover()
	if err != nil {
		return err
	}

	if d.Mode != "hybrid" {
		return fmt.Errorf("hybrid backend required")
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return err
	}

	if len(hierarchies) == 0 {
		return fmt.Errorf("no resource hierarchies")
	}

	state, err := loadResourceState(resourceStatePath)
	if err != nil {
		return fmt.Errorf("experimental manifest required: %w", err)
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	if err := verifyStateBoot(state, bootID); err != nil {
		return err
	}

	if state.State != "creating" &&
		state.State != "removing" {
		return fmt.Errorf("interrupted transaction required")
	}

	byID := make(map[int]Hierarchy)

	for _, h := range hierarchies {
		byID[h.ID] = h
	}

	recorded := make(map[int]OwnedGroup)

	for _, group := range state.Groups {
		h, ok := byID[group.Hierarchy]

		if !ok {
			return fmt.Errorf("unknown recorded hierarchy")
		}

		if group.Path != filepath.Join(
			h.Mount, resourceGroupName,
		) || group.Device != h.Device {
			return fmt.Errorf("recorded identity mismatch")
		}

		recorded[group.Hierarchy] = group
	}

	var groups []OwnedGroup

	// Complete preflight before modifying anything.
	for _, h := range hierarchies {
		path := filepath.Join(
			h.Mount, resourceGroupName,
		)

		_, err := os.Lstat(path)

		if os.IsNotExist(err) {
			if _, ok := recorded[h.ID]; ok &&
				state.State == "creating" {
				return fmt.Errorf(
					"recorded creation group missing: %s",
					path,
				)
			}

			continue
		}

		if err != nil {
			return err
		}

		group, err := inspectOwnedGroup(h)
		if err != nil {
			return err
		}

		if expected, ok := recorded[h.ID]; ok {
			if err := verifyOwnedGroup(
				h, expected,
			); err != nil {
				return err
			}
		} else {
			if state.State != "creating" {
				return fmt.Errorf(
					"unexpected unrecorded group: %s",
					path,
				)
			}

			fmt.Println(
				"EXPERIMENTAL UNRECORDED GROUP:",
				path,
			)
		}

		if err := verifyEmptyGroup(path); err != nil {
			return err
		}

		groups = append(groups, group)

		fmt.Println("CLEANUP PREFLIGHT:", path)
	}

	for i := len(groups) - 1; i >= 0; i-- {
		group := groups[i]
		h := byID[group.Hierarchy]

		if err := verifyOwnedGroup(h, group); err != nil {
			return err
		}

		if err := verifyEmptyGroup(group.Path); err != nil {
			return err
		}

		if err := syscall.Rmdir(group.Path); err != nil {
			return err
		}

		fmt.Println("EXPERIMENTAL REMOVED:", group.Path)
	}

	if err := os.Remove(resourceStatePath); err != nil {
		return err
	}

	if err := syncResourceDirectory(); err != nil {
		return err
	}

	fmt.Println("APN_EXPERIMENTAL_CLEANUP_COMPLETE")

	return nil
}
