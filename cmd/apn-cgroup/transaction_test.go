package main

import "testing"

func TestTransactionTransitions(t *testing.T) {
	tests := []struct {
		from  string
		to    string
		valid bool
	}{
		{"", "creating", true},
		{"creating", "creating", true},
		{"creating", "ready", true},
		{"ready", "removing", true},
		{"removing", "removing", true},

		{"", "ready", false},
		{"", "removing", false},
		{"creating", "removing", false},
		{"ready", "creating", false},
		{"ready", "ready", false},
		{"removing", "creating", false},
		{"removing", "ready", false},
		{"unknown", "ready", false},
		{"creating", "unknown", false},
	}

	for _, tc := range tests {
		t.Run(tc.from+"->"+tc.to, func(t *testing.T) {
			err := validateTransactionTransition(
				tc.from, tc.to,
			)

			if (err == nil) != tc.valid {
				t.Fatalf(
					"expected valid=%v, got %v",
					tc.valid, err,
				)
			}
		})
	}
}

func TestStateBootIdentity(t *testing.T) {
	const current = "11111111-2222-3333-4444-555555555555"
	const stale = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"

	tests := []struct {
		name   string
		stored string
		actual string
		valid  bool
	}{
		{"same boot", current, current, true},
		{"stale boot", stale, current, false},
		{"empty stored boot", "", current, false},
		{"invalid current boot", current, "invalid", false},
		{"empty current boot", current, "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := ResourceState{
				BootID: tc.stored,
			}

			err := verifyStateBoot(state, tc.actual)

			if (err == nil) != tc.valid {
				t.Fatalf(
					"expected valid=%v, got %v",
					tc.valid, err,
				)
			}
		})
	}
}
