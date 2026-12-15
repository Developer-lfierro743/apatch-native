package main

import "testing"

func validPIDState() PIDActivationState {
	return PIDActivationState{
		Schema: 1,
		BootID: "12345678-1234-1234-1234-123456789abc",
		Mount:  "/sys/fs/cgroup",
		Device: 27,
		Inode:  1,
		Phase:  "pending",
	}
}

func TestPIDActivationState(t *testing.T) {
	tests := []struct {
		name string
		edit func(*PIDActivationState)
		bad  bool
	}{
		{"pending", func(s *PIDActivationState) {}, false},
		{"active", func(s *PIDActivationState) {
			s.Phase = "active"
		}, false},
		{"external", func(s *PIDActivationState) {
			s.Phase = "external"
			s.PreviouslyEnabled = true
		}, false},
		{"invalid schema", func(s *PIDActivationState) {
			s.Schema = 99
		}, true},
		{"invalid boot", func(s *PIDActivationState) {
			s.BootID = "invalid"
		}, true},
		{"relative mount", func(s *PIDActivationState) {
			s.Mount = "sys/fs/cgroup"
		}, true},
		{"noncanonical mount", func(s *PIDActivationState) {
			s.Mount = "/sys/fs/../fs/cgroup"
		}, true},
		{"root mount", func(s *PIDActivationState) {
			s.Mount = "/"
		}, true},
		{"missing device", func(s *PIDActivationState) {
			s.Device = 0
		}, true},
		{"missing inode", func(s *PIDActivationState) {
			s.Inode = 0
		}, true},
		{"invalid phase", func(s *PIDActivationState) {
			s.Phase = "unknown"
		}, true},
		{"invalid external origin", func(s *PIDActivationState) {
			s.Phase = "external"
		}, true},
		{"invalid APN origin", func(s *PIDActivationState) {
			s.PreviouslyEnabled = true
		}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := validPIDState()
			tc.edit(&state)

			err := validatePIDActivationState(state)

			if (err != nil) != tc.bad {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}

func TestPIDStateTransition(t *testing.T) {
	tests := []struct {
		name string
		edit func(*PIDActivationState)
		bad  bool
	}{
		{"pending to active", func(s *PIDActivationState) {
			s.Phase = "active"
		}, false},
		{"unchanged pending", func(s *PIDActivationState) {}, true},
		{"changed device", func(s *PIDActivationState) {
			s.Phase = "active"
			s.Device++
		}, true},
		{"changed inode", func(s *PIDActivationState) {
			s.Phase = "active"
			s.Inode++
		}, true},
		{"changed mount", func(s *PIDActivationState) {
			s.Phase = "active"
			s.Mount = "/other/cgroup"
		}, true},
		{"changed boot", func(s *PIDActivationState) {
			s.Phase = "active"
			s.BootID = "abcdef12-1234-1234-1234-123456789abc"
		}, true},
		{"changed origin", func(s *PIDActivationState) {
			s.Phase = "external"
			s.PreviouslyEnabled = true
		}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			previous := validPIDState()
			next := previous
			tc.edit(&next)

			err := validatePIDStateTransition(
				previous, next,
			)

			if (err != nil) != tc.bad {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}

func TestPIDStatePathIsolation(t *testing.T) {
	if pidStatePath == resourceStatePath ||
		pidStatePath == resourceProbeStatePath {
		t.Fatal("PID manifest collides with v1 manifest")
	}

	switch resourceBuildMode {
	case "production":
		if pidStatePath != resourceRuntimeDir+"/pids-state.json" {
			t.Fatal("invalid production PID manifest")
		}
	case "experimental":
		if pidStatePath != resourceRuntimeDir+"/pids-state.faulttest.json" {
			t.Fatal("invalid experimental PID manifest")
		}
	default:
		t.Fatal("unknown build mode")
	}
}
