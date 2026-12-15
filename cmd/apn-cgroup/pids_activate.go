package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func snapshotPIDActivation() (
	PIDActivationState, PIDDelegation, error,
) {
	var state PIDActivationState

	d, err := inspectPIDDelegation()
	if err != nil {
		return state, d, err
	}

	bootID, err := currentBootID()
	if err != nil {
		return state, d, err
	}

	var st syscall.Stat_t

	if err := syscall.Stat(d.Mount, &st); err != nil {
		return state, d, err
	}

	if uint64(st.Dev) != d.Device {
		return state, d, fmt.Errorf(
			"PID hierarchy device changed",
		)
	}

	state = PIDActivationState{
		Schema:            pidStateSchema,
		BootID:            bootID,
		Mount:             d.Mount,
		Device:            d.Device,
		Inode:             uint64(st.Ino),
		PreviouslyEnabled: d.HostEnabled,
	}

	return state, d, nil
}

func samePIDHierarchy(
	a, b PIDActivationState,
) bool {
	return a.Schema == b.Schema &&
		a.BootID == b.BootID &&
		a.Mount == b.Mount &&
		a.Device == b.Device &&
		a.Inode == b.Inode
}

func activatePIDDelegation(authorized bool) error {
	if resourceBuildMode != "production" {
		return fmt.Errorf(
			"host PID activation requires production build",
		)
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}
	defer lock.Close()

	state, d, err := snapshotPIDActivation()
	if err != nil {
		return err
	}

	previous, err := loadPIDState()

	switch {
	case err == nil:
		recovery, err := planPIDRecovery(
			previous, state, d, authorized,
		)
		if err != nil {
			return err
		}

		switch recovery {
		case PIDRecoveryReuse:
			fmt.Println("APN_PID_DELEGATION_ALREADY_ACTIVE")
			return nil

		case PIDRecoveryUncertain:
			previous.Phase = "uncertain"

			if err := savePIDState(previous); err != nil {
				return err
			}

			fmt.Println("APN_PID_ACTIVATION_ORIGIN_UNCERTAIN")
			return nil

		case PIDRecoveryRetry:
			state = previous
			fmt.Println("APN_PID_ACTIVATION_RETRY")

		case PIDRecoveryStale:
			if err := reconcileStalePIDState(
				previous, state, authorized,
			); err != nil {
				return err
			}

			fmt.Println("APN_PID_RECONCILIATION_COMPLETE")
			fmt.Println("Run authorized activation again to evaluate the current boot.")
			return nil

		default:
			return fmt.Errorf("unsupported PID recovery action")
		}

	case errors.Is(err, os.ErrNotExist):
		action, err := planPIDActivation(d, authorized)
		if err != nil {
			return err
		}

		if action == PIDActivationReuse {
			state.Phase = "external"

			if err := savePIDState(state); err != nil {
				return err
			}

			fmt.Println("APN_EXTERNAL_PID_DELEGATION_REUSED")
			return nil
		}

		state.Phase = "pending"

		if err := savePIDState(state); err != nil {
			return err
		}

		fmt.Println("APN_PID_ACTIVATION_PENDING")

	default:
		return fmt.Errorf(
			"existing PID manifest rejected: %w", err,
		)
	}

	before, current, err := snapshotPIDActivation()
	if err != nil {
		return err
	}

	if !samePIDHierarchy(state, before) ||
		!current.Available ||
		current.HostEnabled {
		return fmt.Errorf(
			"host PID configuration changed before activation",
		)
	}

	control := filepath.Join(
		state.Mount,
		"cgroup.subtree_control",
	)

	if err := writeControl(control, "+pids"); err != nil {
		return fmt.Errorf(
			"PID activation write failed: %w", err,
		)
	}

	after, current, err := snapshotPIDActivation()
	if err != nil {
		return err
	}

	if !samePIDHierarchy(state, after) ||
		!current.Available ||
		!current.HostEnabled {
		return fmt.Errorf(
			"PID activation verification failed",
		)
	}

	state.Phase = "active"

	if err := savePIDState(state); err != nil {
		return err
	}

	fmt.Println("APN_HOST_PID_DELEGATION_ACTIVATED")
	return nil
}
