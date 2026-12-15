//go:build !apn_faulttest

package main

import "testing"

func TestProductionFaultDisabled(t *testing.T) {
	t.Setenv(
		"APN_TRANSACTION_FAULT",
		"create-after-initial-manifest",
	)

	if err := transactionFault(
		"create-after-initial-manifest",
	); err != nil {
		t.Fatal("production fault injection enabled")
	}
}
