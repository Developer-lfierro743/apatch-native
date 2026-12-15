package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
)

func commitOwnershipState(state ResourceState) error {
	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	if err := verifyStateBoot(state, bootID); err != nil {
		return err
	}

	previous, err := loadResourceState(resourceStatePath)

	from := ""

	switch {
	case err == nil:
		if err := verifyStateBoot(previous, bootID); err != nil {
			return err
		}

		from = previous.State

	case errors.Is(err, os.ErrNotExist):

	default:
		return err
	}

	if err := validateTransactionTransition(
		from, state.State,
	); err != nil {
		return err
	}

	var prior *ResourceState

	if from != "" {
		prior = &previous
	}

	if err := validateOwnershipChange(prior, state); err != nil {
		return err
	}

	return saveResourceState(resourceStatePath, state)
}

func inspectOwnedGroup(h Hierarchy) (OwnedGroup, error) {
	group := OwnedGroup{}

	path := filepath.Join(h.Mount, resourceGroupName)

	device, err := validateFilesystem(path, 1)
	if err != nil {
		return group, err
	}

	if device != h.Device {
		return group, fmt.Errorf(
			"group device mismatch: %s", path,
		)
	}

	var st syscall.Stat_t

	if err := syscall.Lstat(path, &st); err != nil {
		return group, err
	}

	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR ||
		uint64(st.Dev) != device ||
		st.Ino == 0 {
		return group, fmt.Errorf(
			"invalid group identity: %s", path,
		)
	}

	return OwnedGroup{
		Hierarchy:   h.ID,
		Controllers: append([]string{}, h.Controllers...),
		Path:        path,
		Device:      device,
		Inode:       uint64(st.Ino),
	}, nil
}

func verifyOwnedGroup(
	h Hierarchy,
	expected OwnedGroup,
) error {
	actual, err := inspectOwnedGroup(h)
	if err != nil {
		return err
	}

	if !reflect.DeepEqual(actual, expected) {
		return fmt.Errorf(
			"resource ownership mismatch: %s",
			expected.Path,
		)
	}

	return nil
}
