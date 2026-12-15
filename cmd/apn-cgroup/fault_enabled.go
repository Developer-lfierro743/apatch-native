//go:build apn_faulttest

package main

import (
	"fmt"
	"os"
)

func transactionFault(point string) error {
	if os.Getenv("APN_TRANSACTION_FAULT") != point {
		return nil
	}

	return fmt.Errorf(
		"controlled transaction interruption: %s",
		point,
	)
}
