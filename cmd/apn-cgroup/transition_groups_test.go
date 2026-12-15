package main

import "testing"

func TestOwnershipChanges(t *testing.T) {
	a := OwnedGroup{
		Hierarchy:   1,
		Path:        "/dev/blkio/" + resourceGroupName,
		Device:      26,
		Inode:       100,
		Controllers: []string{"blkio"},
	}

	b := OwnedGroup{
		Hierarchy:   2,
		Path:        "/dev/cpuctl/" + resourceGroupName,
		Device:      28,
		Inode:       200,
		Controllers: []string{"cpu"},
	}

	modified := a
	modified.Inode = 999

	state := func(
		phase string,
		groups ...OwnedGroup,
	) ResourceState {
		return ResourceState{
			Schema:  1,
			Backend: "hybrid",
			BootID:  "11111111-2222-3333-4444-555555555555",
			State:   phase,
			Groups:  groups,
		}
	}

	tests := []struct {
		name  string
		from  ResourceState
		to    ResourceState
		valid bool
	}{
		{"append first", state("creating"),
			state("creating", a), true},

		{"append second", state("creating", a),
			state("creating", a, b), true},

		{"replace identity", state("creating", a),
			state("creating", modified, b), false},

		{"append multiple", state("creating"),
			state("creating", a, b), false},

		{"no append", state("creating", a),
			state("creating", a), false},

		{"commit ready", state("creating", a, b),
			state("ready", a, b), true},

		{"empty ready", state("creating"),
			state("ready"), false},

		{"modified ready", state("creating", a),
			state("ready", modified), false},

		{"begin removal", state("ready", a, b),
			state("removing", a, b), true},

		{"modified removal", state("ready", a, b),
			state("removing", a), false},

		{"remove final", state("removing", a, b),
			state("removing", a), true},

		{"remove last", state("removing", a),
			state("removing"), true},

		{"remove wrong group", state("removing", a, b),
			state("removing", b), false},

		{"remove multiple", state("removing", a, b),
			state("removing"), false},

		{"remove from empty", state("removing"),
			state("removing"), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateOwnershipChange(
				&tc.from, tc.to,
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

func TestInitialOwnershipChange(t *testing.T) {
	state := ResourceState{
		Schema:  1,
		Backend: "hybrid",
		BootID:  "11111111-2222-3333-4444-555555555555",
		State:   "creating",
	}

	if err := validateOwnershipChange(nil, state); err != nil {
		t.Fatal(err)
	}

	state.State = "ready"

	if err := validateOwnershipChange(nil, state); err == nil {
		t.Fatal("initial ready state accepted")
	}
}
