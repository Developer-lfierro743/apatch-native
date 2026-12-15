package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func createPersistentGroups() (resultErr error) {
	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr, lock.Close(),
		)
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

	if len(hierarchies) == 0 || len(hierarchies) > 64 {
		return fmt.Errorf("invalid hierarchy count")
	}

	// Do not adopt existing ownership records.
	if _, err := os.Lstat(resourceStatePath); err == nil {
		return fmt.Errorf("ownership record already exists")
	} else if !os.IsNotExist(err) {
		return err
	}

	if err := verifyGroupAvailability(hierarchies); err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	state := ResourceState{
		Schema:  resourceStateSchema,
		Backend: "hybrid",
		BootID:  bootID,
		State:   "creating",
		Groups:  []OwnedGroup{},
	}

	if err := commitOwnershipState(state); err != nil {
		return err
	}

	fmt.Println("OWNERSHIP TRANSACTION STARTED")

	if err := transactionFault("create-after-initial-manifest"); err != nil {
		return err
	}

	for _, h := range hierarchies {
		path := filepath.Join(h.Mount, resourceGroupName)

		// mkdir must fail if the group already exists.
		if err := os.Mkdir(path, 0755); err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}

		if err := transactionFault("create-before-group-record"); err != nil {
			return err
		}

		group, err := inspectOwnedGroup(h)
		if err != nil {
			return err
		}

		// Persist identity before configuring the group.
		state.Groups = append(state.Groups, group)

		if err := commitOwnershipState(state); err != nil {
			return err
		}

		fmt.Printf(
			"OWNED: %s device=%d inode=%d\n",
			group.Path, group.Device, group.Inode,
		)

		if err := transactionFault("create-after-group-record"); err != nil {
			return err
		}

		if hasController(h, "cpuset") {
			if err := initializeCPUSet(
				h.Mount, path,
			); err != nil {
				return err
			}
		}

		members, err := readControl(
			filepath.Join(path, "cgroup.procs"),
		)
		if err != nil {
			return err
		}

		if members != "" {
			return fmt.Errorf(
				"unexpected group members: %s", path,
			)
		}
	}

	if len(state.Groups) != len(hierarchies) {
		return fmt.Errorf("incomplete resource transaction")
	}

	for i, h := range hierarchies {
		if err := verifyOwnedGroup(
			h, state.Groups[i],
		); err != nil {
			return err
		}

		members, err := readControl(
			filepath.Join(state.Groups[i].Path, "cgroup.procs"),
		)
		if err != nil {
			return err
		}

		if members != "" {
			return fmt.Errorf("group no longer empty")
		}
	}

	state.State = "ready"

	if err := commitOwnershipState(state); err != nil {
		return err
	}

	fmt.Println("OWNERSHIP TRANSACTION COMMITTED")
	fmt.Println("APN_PERSISTENT_GROUPS_CREATED")

	return nil
}
