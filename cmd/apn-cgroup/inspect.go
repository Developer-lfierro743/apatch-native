package main

import (
	"errors"
	"fmt"
	"os"
)

func inspectResourceState() (resultErr error) {
	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(
			resultErr, lock.Close(),
		)
	}()

	if err := verifyHostNamespaces(); err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	state, err := loadResourceState(resourceStatePath)

	if errors.Is(err, os.ErrNotExist) {
		d, err := discover()
		if err != nil {
			return err
		}

		if d.Mode != "hybrid" {
			return fmt.Errorf("unsupported resource backend")
		}

		hierarchies, err := validatedV1Hierarchies(d)
		if err != nil {
			return err
		}

		if len(hierarchies) == 0 {
			return fmt.Errorf("no resource hierarchies")
		}

		if err := verifyGroupAvailability(hierarchies); err != nil {
			fmt.Println("Resource state: UNOWNED")
			return err
		}

		fmt.Println("Resource state: ABSENT")
		fmt.Println("Ownership record: None")
		fmt.Println("Group collisions: None")
		fmt.Println("APN_RESOURCE_STATE_CLEAN")

		return nil
	}

	if err != nil {
		fmt.Println("Resource state: INVALID")
		return err
	}

	fmt.Printf("Backend: %s\n", state.Backend)
	fmt.Printf("Recorded boot: %s\n", state.BootID)
	fmt.Printf("Current boot: %s\n", bootID)
	fmt.Printf("Recorded groups: %d\n", len(state.Groups))

	if err := verifyStateBoot(state, bootID); err != nil {
		fmt.Println("Resource state: STALE")
		return err
	}

	switch state.State {
	case "creating":
		fmt.Println("Resource state: INCOMPLETE_CREATION")
		return fmt.Errorf("validated recovery required")

	case "removing":
		fmt.Println("Resource state: INCOMPLETE_REMOVAL")
		return fmt.Errorf("validated recovery required")

	case "ready":
		if _, err := verifyReadyOwnership(); err != nil {
			fmt.Println("Resource state: INCONSISTENT")
			return err
		}

		fmt.Println("Resource state: READY")
		fmt.Println("APN_RESOURCE_STATE_READY")

		return nil

	default:
		return fmt.Errorf("unsupported resource state")
	}
}
