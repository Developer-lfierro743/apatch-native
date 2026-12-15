package main

import (
	"fmt"
	"os"
)

func verifyHostNamespaces() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("root privileges required")
	}

	for _, name := range []string{"cgroup", "mnt"} {
		current, err := os.Readlink(
			"/proc/self/ns/" + name,
		)
		if err != nil {
			return err
		}

		host, err := os.Readlink(
			"/proc/1/ns/" + name,
		)
		if err != nil {
			return err
		}

		if current != host {
			return fmt.Errorf(
				"host namespace mismatch: %s",
				name,
			)
		}
	}

	return nil
}

func verifyStateBoot(
	state ResourceState,
	bootID string,
) error {
	if !bootIDPattern.MatchString(bootID) {
		return fmt.Errorf("invalid current boot identity")
	}

	if state.BootID != bootID {
		return fmt.Errorf("stale resource ownership record")
	}

	return nil
}

func validateTransactionTransition(
	from, to string,
) error {
	switch {
	case from == "" && to == "creating":
	case from == "creating" && to == "creating":
	case from == "creating" && to == "ready":
	case from == "ready" && to == "removing":
	case from == "removing" && to == "removing":
	default:
		return fmt.Errorf(
			"invalid resource transition: %q -> %q",
			from, to,
		)
	}

	return nil
}

func verifyGroupAvailability(
	hierarchies []Hierarchy,
) error {
	for _, h := range hierarchies {
		path := h.Mount + "/" + resourceGroupName

		_, err := os.Lstat(path)

		switch {
		case err == nil:
			return fmt.Errorf(
				"resource group collision: %s",
				path,
			)
		case !os.IsNotExist(err):
			return err
		}
	}

	return nil
}
