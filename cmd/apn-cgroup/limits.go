package main

import (
	"fmt"
	"path/filepath"
)

func configureProbeLimits(h Hierarchy, path string) error {
	controls := map[string]string{}

	if hasController(h, "memory") {
		controls["memory.limit_in_bytes"] = "268435456"
	}

	if hasController(h, "cpu") {
		controls["cpu.cfs_period_us"] = "100000"
		controls["cpu.cfs_quota_us"] = "50000"
	}

	for _, name := range []string{
		"memory.limit_in_bytes",
		"cpu.cfs_period_us",
		"cpu.cfs_quota_us",
	} {
		value, exists := controls[name]
		if !exists {
			continue
		}

		file := filepath.Join(path, name)

		if err := writeControl(file, value); err != nil {
			return err
		}

		actual, err := readControl(file)
		if err != nil {
			return err
		}

		if actual != value {
			return fmt.Errorf(
				"limit mismatch: %s expected=%s actual=%s",
				name, value, actual,
			)
		}

		fmt.Printf("LIMIT VERIFIED: %s=%s\n", name, actual)
	}

	return nil
}
