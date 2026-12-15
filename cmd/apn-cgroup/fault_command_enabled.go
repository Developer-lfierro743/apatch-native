//go:build apn_faulttest

package main

func runExperimentalCleanup() error {
	return cleanupExperimentalResources()
}
