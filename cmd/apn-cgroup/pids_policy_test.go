package main

import "testing"

func TestPlanPIDActivation(t *testing.T) {
	tests := []struct {
		name       string
		available  bool
		enabled    bool
		authorized bool
		want       PIDActivationAction
		wantError  bool
	}{
		{"unavailable", false, false, false, "", true},
		{"unavailable authorized", false, false, true, "", true},
		{"disabled unauthorized", true, false, false, "", true},
		{"disabled authorized", true, false, true, PIDActivationEnable, false},
		{"already enabled", true, true, false, PIDActivationReuse, false},
		{"enabled authorized", true, true, true, PIDActivationReuse, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := PIDDelegation{
				Available:   tc.available,
				HostEnabled: tc.enabled,
			}

			got, err := planPIDActivation(
				state, tc.authorized,
			)

			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tc.want {
				t.Fatalf(
					"action = %q; want %q",
					got, tc.want,
				)
			}
		})
	}
}
