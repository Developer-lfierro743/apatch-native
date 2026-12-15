package main

import (
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

// Caller must hold the resource lifecycle lock.
func reconcileStalePIDState(
	previous PIDActivationState,
	current PIDActivationState,
	authorized bool,
) error {
	if !authorized {
		return fmt.Errorf(
			"stale PID reconciliation requires authorization",
		)
	}

	if err := verifyHostNamespaces(); err != nil {
		return err
	}

	if err := validatePIDActivationState(previous); err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	if current.BootID != bootID ||
		previous.BootID == bootID {
		return fmt.Errorf(
			"invalid stale PID reconciliation identity",
		)
	}

	actual, err := loadPIDState()
	if err != nil {
		return err
	}

	if actual != previous {
		return fmt.Errorf(
			"PID manifest changed before reconciliation",
		)
	}

	archive := filepath.Join(
		resourceRuntimeDir,
		filepath.Base(pidStatePath)+
			".stale-"+previous.BootID,
	)

	// Atomically archive without replacing existing records.
	if err := renamePIDStateNoReplace(
		pidStatePath, archive,
	); err != nil {
		return fmt.Errorf(
			"PID manifest archival failed: %w", err,
		)
	}

	if err := syncResourceDirectory(); err != nil {
		return err
	}

	fmt.Println("APN_STALE_PID_MANIFEST_ARCHIVED")
	fmt.Printf("Archive: %s\n", archive)

	return nil
}

func renamePIDStateNoReplace(
	source, destination string,
) error {
	from, err := syscall.BytePtrFromString(source)
	if err != nil {
		return err
	}

	to, err := syscall.BytePtrFromString(destination)
	if err != nil {
		return err
	}

	const renameNoReplace = 1
	atFDCWD := -100

	_, _, errno := syscall.Syscall6(
		syscall.SYS_RENAMEAT2,
		uintptr(atFDCWD),
		uintptr(unsafe.Pointer(from)),
		uintptr(atFDCWD),
		uintptr(unsafe.Pointer(to)),
		renameNoReplace,
		0,
	)

	if errno != 0 {
		return errno
	}

	return nil
}
