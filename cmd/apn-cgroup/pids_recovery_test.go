package main

import "testing"

func TestPlanPIDRecovery(t *testing.T) {
	tests := []struct {
		name       string
		phase      string
		enabled    bool
		authorized bool
		stale      bool
		want       PIDRecoveryAction
		bad        bool
	}{
		{"pending disabled", "pending", false, true, false, PIDRecoveryRetry, false},
		{"pending unauthorized", "pending", false, false, false, "", true},
		{"pending enabled", "pending", true, false, false, PIDRecoveryUncertain, false},
		{"active enabled", "active", true, false, false, PIDRecoveryReuse, false},
		{"active disabled", "active", false, true, false, "", true},
		{"external enabled", "external", true, false, false, PIDRecoveryReuse, false},
		{"external disabled", "external", false, true, false, "", true},
		{"previous boot disabled", "active", false, true, true, PIDRecoveryStale, false},
		{"previous boot enabled", "active", true, true, true, PIDRecoveryStale, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			previous := validPIDState()
			previous.Phase = tc.phase
			previous.PreviouslyEnabled = tc.phase == "external"

			current := previous

			if tc.stale {
				current.BootID = "abcdef12-1234-1234-1234-123456789abc"
			}

			d := PIDDelegation{
				Available:   true,
				HostEnabled: tc.enabled,
			}

			got, err := planPIDRecovery(
				previous, current, d, tc.authorized,
			)

			if (err != nil) != tc.bad {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf("action = %q; want %q", got, tc.want)
			}
		})
	}
}
