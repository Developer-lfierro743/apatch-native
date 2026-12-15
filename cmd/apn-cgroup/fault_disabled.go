//go:build !apn_faulttest

package main

func transactionFault(point string) error {
	return nil
}
