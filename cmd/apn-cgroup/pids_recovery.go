package main

import "fmt"

type PIDRecoveryAction string

const (
	PIDRecoveryRetry     PIDRecoveryAction = "retry"
	PIDRecoveryUncertain PIDRecoveryAction = "uncertain"
	PIDRecoveryReuse     PIDRecoveryAction = "reuse"
	PIDRecoveryStale     PIDRecoveryAction = "stale"
)

func planPIDRecovery(
	previous PIDActivationState,
	current PIDActivationState,
	delegation PIDDelegation,
	authorized bool,
) (PIDRecoveryAction, error) {
	if err := validatePIDActivationState(previous); err != nil {
		return "", err
	}

	if !delegation.Available {
		return "", fmt.Errorf("PID controller unavailable")
	}

	if previous.BootID != current.BootID {
		return PIDRecoveryStale, nil
	}

	if !samePIDHierarchy(previous, current) {
		return "", fmt.Errorf("PID hierarchy identity changed")
	}

	switch previous.Phase {
	case "pending":
		if delegation.HostEnabled {
			return PIDRecoveryUncertain, nil
		}

		if !authorized {
			return "", fmt.Errorf(
				"PID activation retry requires authorization",
			)
		}

		return PIDRecoveryRetry, nil

	case "active", "external", "uncertain":
		if !delegation.HostEnabled {
			return "", fmt.Errorf(
				"recorded PID delegation no longer active",
			)
		}

		return PIDRecoveryReuse, nil

	default:
		return "", fmt.Errorf("invalid recovery phase")
	}
}
