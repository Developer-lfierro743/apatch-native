package main

import (
	"fmt"
	"path/filepath"
)

const pidStateSchema = 1

type PIDActivationState struct {
	Schema            int    `json:"schema"`
	BootID            string `json:"boot_id"`
	Mount             string `json:"mount"`
	Device            uint64 `json:"device"`
	Inode             uint64 `json:"inode"`
	Phase             string `json:"phase"`
	PreviouslyEnabled bool   `json:"previously_enabled"`
}

func validatePIDActivationState(
	state PIDActivationState,
) error {
	if state.Schema != pidStateSchema {
		return fmt.Errorf("unsupported PID state schema")
	}

	if !bootIDPattern.MatchString(state.BootID) {
		return fmt.Errorf("invalid PID state boot identity")
	}

	if !filepath.IsAbs(state.Mount) ||
		filepath.Clean(state.Mount) != state.Mount ||
		state.Mount == "/" {
		return fmt.Errorf("invalid PID hierarchy path")
	}

	if state.Device == 0 || state.Inode == 0 {
		return fmt.Errorf("invalid PID hierarchy identity")
	}

	switch state.Phase {
	case "pending", "active", "uncertain":
		if state.PreviouslyEnabled {
			return fmt.Errorf(
				"inconsistent APN activation origin",
			)
		}

	case "external":
		if !state.PreviouslyEnabled {
			return fmt.Errorf(
				"inconsistent external activation origin",
			)
		}

	default:
		return fmt.Errorf("invalid PID activation phase")
	}

	return nil
}

func validatePIDStateTransition(
	previous, next PIDActivationState,
) error {
	if err := validatePIDActivationState(previous); err != nil {
		return err
	}

	if err := validatePIDActivationState(next); err != nil {
		return err
	}

	if previous.Schema != next.Schema ||
		previous.BootID != next.BootID ||
		previous.Mount != next.Mount ||
		previous.Device != next.Device ||
		previous.Inode != next.Inode ||
		previous.PreviouslyEnabled != next.PreviouslyEnabled {
		return fmt.Errorf("PID activation identity changed")
	}

	if previous.Phase != "pending" ||
		(next.Phase != "active" && next.Phase != "uncertain") {
		return fmt.Errorf(
			"invalid PID state transition: %s -> %s",
			previous.Phase, next.Phase,
		)
	}

	return nil
}
