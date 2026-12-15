package main

import "testing"

func TestExperimentalCleanupCommandProtection(t *testing.T) {
	if resourceBuildMode == "production" {
		err := run([]string{"fault-cleanup"})

		if err == nil ||
			err.Error() != "experimental cleanup unavailable" {
			t.Fatalf("production cleanup not rejected: %v", err)
		}

		return
	}

	err := run([]string{"fault-cleanup", "--force"})

	if err == nil ||
		err.Error() != "invalid experimental cleanup arguments" {
		t.Fatalf("invalid cleanup arguments accepted: %v", err)
	}
}

func TestProductionCleanupHandlerProtection(t *testing.T) {
	if resourceBuildMode != "production" {
		t.Skip("production-only protection")
	}

	if err := runExperimentalCleanup(); err == nil {
		t.Fatal("production cleanup handler accepted")
	}
}
