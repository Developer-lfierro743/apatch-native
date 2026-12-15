package main

import "testing"

func TestContainsController(t *testing.T) {
	tests := []struct {
		value string
		name  string
		want  bool
	}{
		{"pids", "pids", true},
		{"cpu memory pids", "pids", true},
		{"cpu\tpids\nmemory", "pids", true},
		{"", "pids", false},
		{"cpu memory", "pids", false},
		{"notpids", "pids", false},
		{"pids-extra", "pids", false},
		{"+pids", "pids", false},
		{"-pids", "pids", false},
	}

	for _, tc := range tests {
		if got := containsController(
			tc.value, tc.name,
		); got != tc.want {
			t.Errorf(
				"containsController(%q, %q) = %t; want %t",
				tc.value, tc.name, got, tc.want,
			)
		}
	}
}
