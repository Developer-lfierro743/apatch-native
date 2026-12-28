package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

func reconcileResourceBoot() (resultErr error) {
	if resourceBuildMode != "production" {
		return fmt.Errorf("production resource recovery required")
	}

	lock, err := acquireResourceLock()
	if err != nil {
		return err
	}

	defer func() {
		resultErr = errors.Join(resultErr, lock.Close())
	}()

	if err := verifyHostNamespaces(); err != nil {
		return err
	}

	previous, err := loadResourceState(resourceStatePath)

	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("APN_RESOURCE_MANIFEST_ABSENT")
		return nil
	}

	if err != nil {
		return err
	}

	bootID, err := currentBootID()
	if err != nil {
		return err
	}

	if previous.BootID == bootID {
		fmt.Println("APN_CURRENT_BOOT_RESOURCE_STATE_PRESERVED")
		return nil
	}

	d, err := discover()
	if err != nil {
		return err
	}

	if d.Mode != "hybrid" {
		return fmt.Errorf("resource backend changed")
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return err
	}

	if len(hierarchies) == 0 {
		return fmt.Errorf("no validated resource hierarchies")
	}

	if err := verifyGroupAvailability(hierarchies); err != nil {
		return fmt.Errorf("resource collision: %w", err)
	}

	// Never archive ownership while a recorded path still exists.
	for _, group := range previous.Groups {
		if _, err := os.Lstat(group.Path); err == nil {
			return fmt.Errorf(
				"recorded resource path still exists: %s",
				group.Path,
			)
		} else if !os.IsNotExist(err) {
			return err
		}
	}

	actual, err := loadResourceState(resourceStatePath)
	if err != nil {
		return err
	}

	if !reflect.DeepEqual(previous, actual) {
		return fmt.Errorf("resource manifest changed")
	}

	archive := filepath.Join(
		resourceRuntimeDir,
		filepath.Base(resourceStatePath)+
			".stale-"+previous.BootID,
	)

	if err := renamePIDStateNoReplace(
		resourceStatePath, archive,
	); err != nil {
		return fmt.Errorf("resource archival failed: %w", err)
	}

	if err := syncResourceDirectory(); err != nil {
		return err
	}

	fmt.Println("APN_STALE_RESOURCE_MANIFEST_ARCHIVED")
	fmt.Printf("Archive: %s\n", archive)

	return nil
}
