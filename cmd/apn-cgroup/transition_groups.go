package main

import (
	"fmt"
	"reflect"
)

func sameOwnedGroups(a, b []OwnedGroup) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			return false
		}
	}

	return true
}

func validateOwnershipChange(
	previous *ResourceState,
	next ResourceState,
) error {
	if previous == nil {
		if next.State != "creating" ||
			len(next.Groups) != 0 {
			return fmt.Errorf(
				"invalid initial ownership transaction",
			)
		}

		return nil
	}

	if previous.Schema != next.Schema ||
		previous.Backend != next.Backend ||
		previous.BootID != next.BootID {
		return fmt.Errorf(
			"ownership transaction identity changed",
		)
	}

	if err := validateTransactionTransition(
		previous.State, next.State,
	); err != nil {
		return err
	}

	old := previous.Groups
	newGroups := next.Groups

	switch {
	case previous.State == "creating" &&
		next.State == "creating":

		if len(newGroups) != len(old)+1 ||
			!sameOwnedGroups(old, newGroups[:len(old)]) {
			return fmt.Errorf(
				"creation must append exactly one group",
			)
		}

	case previous.State == "creating" &&
		next.State == "ready":

		if len(old) == 0 ||
			!sameOwnedGroups(old, newGroups) {
			return fmt.Errorf(
				"invalid ready ownership transition",
			)
		}

	case previous.State == "ready" &&
		next.State == "removing":

		if !sameOwnedGroups(old, newGroups) {
			return fmt.Errorf(
				"removal must preserve initial ownership",
			)
		}

	case previous.State == "removing" &&
		next.State == "removing":

		if len(old) == 0 ||
			len(newGroups) != len(old)-1 ||
			!sameOwnedGroups(
				old[:len(old)-1], newGroups,
			) {
			return fmt.Errorf(
				"removal must release exactly one final group",
			)
		}
	}

	return nil
}
