package main

import "fmt"

type PIDActivationAction string

const (
	PIDActivationReuse  PIDActivationAction = "reuse"
	PIDActivationEnable PIDActivationAction = "enable"
)

func planPIDActivation(
	state PIDDelegation,
	authorized bool,
) (PIDActivationAction, error) {
	if !state.Available {
		return "", fmt.Errorf(
			"PID controller unavailable",
		)
	}

	if state.HostEnabled {
		return PIDActivationReuse, nil
	}

	if !authorized {
		return "", fmt.Errorf(
			"host-wide PID activation requires explicit authorization",
		)
	}

	return PIDActivationEnable, nil
}
