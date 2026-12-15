//go:build !apn_faulttest

package main

import "fmt"

func runExperimentalCleanup() error {
	return fmt.Errorf("experimental cleanup unavailable")
}
