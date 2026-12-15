//go:build !apn_faulttest

package main

import "fmt"

func probePIDPersistence() error {
	return fmt.Errorf("experimental PID probe unavailable")
}
