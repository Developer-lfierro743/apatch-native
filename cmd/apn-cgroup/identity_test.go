package main

import (
	"path/filepath"
	"testing"
)

func TestResourceBuildIdentity(t *testing.T) {
	switch resourceBuildMode {
	case "production":
		if resourceGroupName != "apatch-native" {
			t.Fatal("incorrect production group")
		}

		if filepath.Base(resourceStatePath) != "cgroup-state.json" {
			t.Fatal("incorrect production manifest")
		}

		if filepath.Base(resourceProbeStatePath) != "cgroup-state.probe.json" {
			t.Fatal("incorrect production probe manifest")
		}

	case "experimental":
		if resourceGroupName != "apn-faulttest" {
			t.Fatal("incorrect experimental group")
		}

		if filepath.Base(resourceStatePath) != "cgroup-state.faulttest.json" {
			t.Fatal("incorrect experimental manifest")
		}

		if filepath.Base(resourceProbeStatePath) != "cgroup-state.faulttest.probe.json" {
			t.Fatal("incorrect experimental probe manifest")
		}

	default:
		t.Fatal("unknown resource build mode")
	}
}

func TestResourceGroupIsolation(t *testing.T) {
	state := ResourceState{
		Schema:  resourceStateSchema,
		Backend: "hybrid",
		BootID:  "11111111-2222-3333-4444-555555555555",
		State:   "ready",
		Groups: []OwnedGroup{
			{
				Hierarchy:   1,
				Controllers: []string{"memory"},
				Path:        "/dev/memcg/" + resourceGroupName,
				Device:      30,
				Inode:       100,
			},
		},
	}

	if err := validateResourceState(state); err != nil {
		t.Fatal(err)
	}

	other := "apn-faulttest"

	if resourceBuildMode == "experimental" {
		other = "apatch-native"
	}

	state.Groups[0].Path = "/dev/memcg/" + other

	if err := validateResourceState(state); err == nil {
		t.Fatal("cross-build group identity accepted")
	}
}

func TestForeignManifestRejected(t *testing.T) {
	foreign := []string{
		resourceRuntimeDir + "/cgroup-state.faulttest.json",
		resourceRuntimeDir + "/cgroup-state.faulttest.probe.json",
	}

	if resourceBuildMode == "experimental" {
		foreign = []string{
			resourceRuntimeDir + "/cgroup-state.json",
			resourceRuntimeDir + "/cgroup-state.probe.json",
		}
	}

	for _, path := range foreign {
		if err := validateStatePath(path); err == nil ||
			err.Error() != "unsupported resource state path" {
			t.Fatalf("foreign manifest not rejected: %s: %v", path, err)
		}
	}
}
