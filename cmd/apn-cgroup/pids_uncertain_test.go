package main

import "testing"

func TestPIDUncertainRecovery(t *testing.T) {
	pending := validPIDState()

	uncertain := pending
	uncertain.Phase = "uncertain"

	if err := validatePIDActivationState(uncertain); err != nil {
		t.Fatal(err)
	}

	if err := validatePIDStateTransition(
		pending, uncertain,
	); err != nil {
		t.Fatal(err)
	}

	d := PIDDelegation{
		Available:   true,
		HostEnabled: true,
	}

	action, err := planPIDRecovery(
		uncertain, uncertain, d, false,
	)

	if err != nil || action != PIDRecoveryReuse {
		t.Fatalf("uncertain reuse failed: %v %v", action, err)
	}

	d.HostEnabled = false

	if _, err := planPIDRecovery(
		uncertain, uncertain, d, true,
	); err == nil {
		t.Fatal("disabled controller conflict accepted")
	}

	active := uncertain
	active.Phase = "active"

	if err := validatePIDStateTransition(
		uncertain, active,
	); err == nil {
		t.Fatal("uncertain origin promoted to confirmed activation")
	}

	invalid := uncertain
	invalid.PreviouslyEnabled = true

	if err := validatePIDActivationState(invalid); err == nil {
		t.Fatal("inconsistent uncertain origin accepted")
	}

	t.Log("APN_UNCERTAIN_RECOVERY_VERIFIED")
}
