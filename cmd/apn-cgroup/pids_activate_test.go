package main

import "testing"

func TestSamePIDHierarchy(t *testing.T) {
	tests := []struct {
		name string
		edit func(*PIDActivationState)
		want bool
	}{
		{"identical", func(s *PIDActivationState) {}, true},
		{"changed schema", func(s *PIDActivationState) {
			s.Schema++
		}, false},
		{"changed boot", func(s *PIDActivationState) {
			s.BootID = "different"
		}, false},
		{"changed mount", func(s *PIDActivationState) {
			s.Mount = "/other/cgroup"
		}, false},
		{"changed device", func(s *PIDActivationState) {
			s.Device++
		}, false},
		{"changed inode", func(s *PIDActivationState) {
			s.Inode++
		}, false},
		{"changed phase", func(s *PIDActivationState) {
			s.Phase = "active"
		}, true},
		{"changed controller state", func(s *PIDActivationState) {
			s.PreviouslyEnabled = true
		}, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := validPIDState()
			b := a
			tc.edit(&b)

			if samePIDHierarchy(a, b) != tc.want {
				t.Fatal("unexpected hierarchy identity result")
			}
		})
	}
}
