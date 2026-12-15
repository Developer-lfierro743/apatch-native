package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
)

func probeResourceState() (resultErr error) {
	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr,
			lock.Close(),
		)
	}()

	if _, err := os.Lstat(resourceProbeStatePath); err == nil {
		return fmt.Errorf("previous probe state exists")
	} else if !os.IsNotExist(err) {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	state := ResourceState{
		Schema:  resourceStateSchema,
		Backend: "hybrid",
		BootID:  bootID,
		State:   "creating",
		Groups:  []OwnedGroup{},
	}

	defer func() {
		err := os.Remove(resourceProbeStatePath)

		if err != nil && !os.IsNotExist(err) {
			resultErr = errors.Join(resultErr, err)
			return
		}

		resultErr = errors.Join(
			resultErr,
			syncResourceDirectory(),
		)
	}()

	for _, phase := range []string{
		"creating",
		"ready",
		"removing",
	} {
		state.State = phase

		if err := saveResourceState(
			resourceProbeStatePath, state,
		); err != nil {
			return err
		}

		actual, err := loadResourceState(
			resourceProbeStatePath,
		)
		if err != nil {
			return err
		}

		if !reflect.DeepEqual(state, actual) {
			return fmt.Errorf(
				"state round-trip mismatch: %s",
				phase,
			)
		}

		fmt.Printf("STATE VERIFIED: %s\n", phase)
	}

	fmt.Println("BOOT ID VERIFIED:", bootID)
	fmt.Println("APN_STATE_ROUNDTRIP_VERIFIED")

	return nil
}
