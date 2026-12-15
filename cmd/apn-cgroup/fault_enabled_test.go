//go:build apn_faulttest

package main

import "testing"

func TestExperimentalFaultEnabled(t *testing.T) {
	t.Setenv(
		"APN_TRANSACTION_FAULT",
		"create-after-initial-manifest",
	)

	if err := transactionFault(
		"create-after-initial-manifest",
	); err == nil {
		t.Fatal("expected controlled interruption")
	}
}

func TestExperimentalFaultMismatch(t *testing.T) {
	t.Setenv(
		"APN_TRANSACTION_FAULT",
		"create-after-initial-manifest",
	)

	if err := transactionFault(
		"remove-after-phase-change",
	); err != nil {
		t.Fatal(err)
	}
}

func TestExperimentalFaultUnset(t *testing.T) {
	t.Setenv("APN_TRANSACTION_FAULT", "")

	if err := transactionFault(
		"create-after-initial-manifest",
	); err != nil {
		t.Fatal(err)
	}
}
