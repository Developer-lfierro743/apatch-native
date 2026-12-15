//go:build apn_faulttest

package main

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

func probePIDPersistence() (resultErr error) {
	if resourceBuildMode != "experimental" {
		return fmt.Errorf("experimental build required")
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}
	defer lock.Close()

	if err := verifyHostNamespaces(); err != nil {
		return err
	}

	if _, err := os.Lstat(pidStatePath); err == nil {
		return fmt.Errorf("experimental PID manifest already exists")
	} else if !os.IsNotExist(err) {
		return err
	}

	d, err := inspectPIDDelegation()
	if err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	var st syscall.Stat_t

	if err := syscall.Stat(d.Mount, &st); err != nil {
		return err
	}

	state := PIDActivationState{
		Schema: pidStateSchema,
		BootID: bootID,
		Mount:  d.Mount,
		Device: d.Device,
		Inode:  uint64(st.Ino),
		Phase:  "pending",
	}

	defer func() {
		err := os.Remove(pidStatePath)
		if err != nil && !os.IsNotExist(err) {
			resultErr = errors.Join(resultErr, err)
			return
		}

		resultErr = errors.Join(
			resultErr,
			syncResourceDirectory(),
		)
	}()

	if err := savePIDState(state); err != nil {
		return err
	}

	actual, err := loadPIDState()
	if err != nil {
		return err
	}

	if actual != state {
		return fmt.Errorf("pending state mismatch")
	}

	fmt.Println("PID_PENDING_STATE_VERIFIED")

	state.Phase = "active"

	if err := savePIDState(state); err != nil {
		return err
	}

	actual, err = loadPIDState()
	if err != nil {
		return err
	}

	if actual != state {
		return fmt.Errorf("active state mismatch")
	}

	fmt.Println("PID_ACTIVE_STATE_VERIFIED")

	invalid := state
	invalid.Inode++

	if err := savePIDState(invalid); err == nil {
		return fmt.Errorf("invalid transition accepted")
	}

	actual, err = loadPIDState()
	if err != nil {
		return err
	}

	if actual != state {
		return fmt.Errorf("manifest changed after rejection")
	}

	fmt.Println("PID_INVALID_TRANSITION_REJECTED")

	after, err := inspectPIDDelegation()
	if err != nil {
		return err
	}

	if after != d {
		return fmt.Errorf("host delegation changed during probe")
	}

	fmt.Println("PID_HOST_CONFIGURATION_UNCHANGED")

	return nil
}
