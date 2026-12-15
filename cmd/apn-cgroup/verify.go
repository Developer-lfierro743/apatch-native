package main

import (
	"errors"
	"fmt"
)

func verifyReadyOwnership() (ResourceState, error) {
	var empty ResourceState

	if err := verifyHostNamespaces(); err != nil {
		return empty, err
	}

	state, err := loadResourceState(resourceStatePath)
	if err != nil {
		return empty, err
	}

	bootID, err := currentBootID()
	if err != nil {
		return empty, err
	}

	if err := verifyStateBoot(state, bootID); err != nil {
		return empty, err
	}

	if state.State != "ready" {
		return empty, fmt.Errorf(
			"resource transaction not ready: %s",
			state.State,
		)
	}

	d, err := discover()
	if err != nil {
		return empty, err
	}

	if d.Mode != state.Backend {
		return empty, fmt.Errorf("resource backend mismatch")
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return empty, err
	}

	if len(hierarchies) == 0 ||
		len(hierarchies) != len(state.Groups) {
		return empty, fmt.Errorf(
			"resource hierarchy count mismatch",
		)
	}

	recorded := make(map[int]OwnedGroup)

	for _, group := range state.Groups {
		recorded[group.Hierarchy] = group
	}

	for _, h := range hierarchies {
		group, exists := recorded[h.ID]

		if !exists {
			return empty, fmt.Errorf(
				"missing ownership for hierarchy %d",
				h.ID,
			)
		}

		if err := verifyOwnedGroup(h, group); err != nil {
			return empty, err
		}
	}

	return state, nil
}

func runOwnershipVerification() (resultErr error) {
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

	fmt.Printf("Backend: %s\n", state.Backend)
	fmt.Printf("Transaction: %s\n", state.State)

	for _, group := range state.Groups {
		fmt.Printf(
			"VERIFIED: %s device=%d inode=%d\n",
			group.Path, group.Device, group.Inode,
		)
	}

	fmt.Println("APN_RESOURCE_OWNERSHIP_VERIFIED")

	return nil
}
