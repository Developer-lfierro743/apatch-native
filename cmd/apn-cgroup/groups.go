package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func hasController(h Hierarchy, name string) bool {
	for _, controller := range h.Controllers {
		if controller == name {
			return true
		}
	}
	return false
}

func writeControl(path, value string) error {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	_, writeErr := f.WriteString(value + "\n")
	return errors.Join(writeErr, f.Close())
}

func readControl(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

func initializeCPUSet(parent, child string) error {
	for _, prefix := range []string{"", "cpuset."} {
		cpusFile := prefix + "cpus"
		memsFile := prefix + "mems"

		_, err := os.Stat(filepath.Join(child, cpusFile))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}

		mems, err := readControl(
			filepath.Join(parent, prefix+"effective_mems"),
		)
		if os.IsNotExist(err) {
			mems, err = readControl(
				filepath.Join(parent, memsFile),
			)
		}
		if err != nil {
			return err
		}

		cpus, err := readControl(
			filepath.Join(parent, prefix+"effective_cpus"),
		)
		if os.IsNotExist(err) {
			cpus, err = readControl(
				filepath.Join(parent, cpusFile),
			)
		}
		if err != nil {
			return err
		}

		if cpus == "" || mems == "" {
			return fmt.Errorf("empty parent CPUSET")
		}

		if err := writeControl(
			filepath.Join(child, memsFile), mems,
		); err != nil {
			return err
		}

		if err := writeControl(
			filepath.Join(child, cpusFile), cpus,
		); err != nil {
			return err
		}

		fmt.Printf("CPUSET initialized: CPUs=%s MEMs=%s\n",
			cpus, mems)

		return nil
	}

	return fmt.Errorf("unsupported CPUSET interface")
}

func probeGroups(failAfter int, workload bool) (resultErr error) {
	if os.Geteuid() != 0 {
		return fmt.Errorf("root privileges required")
	}

	d, err := discover()
	if err != nil {
		return err
	}

	if d.Mode != "hybrid" {
		return fmt.Errorf("hybrid backend required for this probe")
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return err
	}

	if len(hierarchies) == 0 {
		return fmt.Errorf("no v1 hierarchies discovered")
	}

	name := fmt.Sprintf("apn-go-probe-%d", os.Getpid())
	created := []string{}

	defer func() {
		for i := len(created) - 1; i >= 0; i-- {
			path := created[i]

			if err := syscall.Rmdir(path); err != nil {
				resultErr = errors.Join(
					resultErr,
					fmt.Errorf("cleanup %s: %w", path, err),
				)
				continue
			}

			fmt.Printf("REMOVED: %s\n", path)
		}
	}()

	for _, h := range hierarchies {
		path := filepath.Join(h.Mount, name)

		if err := os.Mkdir(path, 0755); err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}

		created = append(created, path)

		fmt.Printf("CREATED: %s [%s]\n",
			path, strings.Join(h.Controllers, ","))

		device, err := validateFilesystem(path, 1)
		if err != nil {
			return err
		}

		if device != h.Device {
			return fmt.Errorf("group device mismatch: %s", path)
		}

		if hasController(h, "cpuset") {
			if err := initializeCPUSet(h.Mount, path); err != nil {
				return err
			}
		}

		members, err := readControl(
			filepath.Join(path, "cgroup.procs"),
		)
		if err != nil {
			return err
		}

		if members != "" {
			return fmt.Errorf("unexpected group members: %s", path)
		}

		if workload {
			if err := configureProbeLimits(h, path); err != nil {
				return err
			}
		}

		fmt.Printf("VERIFIED: %s\n", path)

		if failAfter > 0 && len(created) == failAfter {
			return fmt.Errorf(
				"controlled failure after %d groups",
				failAfter,
			)
		}

	}

	fmt.Println("All temporary resource groups verified")

	if workload {
		if err := probeWorkload(created); err != nil {
			return err
		}
	}

	return nil
}
