package main

import (
	"errors"
	"fmt"
	"time"
)

func probeResourceLock() (resultErr error) {
	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(resultErr, lock.Close())
	}()

	fmt.Println("APN_RESOURCE_LOCK_ACQUIRED")

	time.Sleep(5 * time.Second)

	fmt.Println("APN_RESOURCE_LOCK_RELEASING")

	return nil
}
