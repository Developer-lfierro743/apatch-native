package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
)

const (
	cgroupV1Magic = 0x27e0eb
	cgroupV2Magic = 0x63677270
)

type Hierarchy struct {
	ID          int      `json:"id"`
	Mount       string   `json:"mount"`
	Device      uint64   `json:"device"`
	Controllers []string `json:"controllers"`
}

func validateFilesystem(path string, version int) (uint64, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return 0, fmt.Errorf("invalid mount path: %s", path)
	}

	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return 0, err
	}

	if canonical != path {
		return 0, fmt.Errorf("noncanonical mount: %s", path)
	}

	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}

	if !info.IsDir() {
		return 0, fmt.Errorf("not a directory: %s", path)
	}

	var fs syscall.Statfs_t

	if err := syscall.Statfs(path, &fs); err != nil {
		return 0, err
	}

	var expected int64

	switch version {
	case 1:
		expected = cgroupV1Magic
	case 2:
		expected = cgroupV2Magic
	default:
		return 0, fmt.Errorf("unsupported cgroup version")
	}

	if int64(fs.Type) != expected {
		return 0, fmt.Errorf(
			"incorrect filesystem at %s: %#x",
			path, fs.Type,
		)
	}

	var st syscall.Stat_t

	if err := syscall.Stat(path, &st); err != nil {
		return 0, err
	}

	return uint64(st.Dev), nil
}

func validatedV1Hierarchies(d Discovery) ([]Hierarchy, error) {
	groups := make(map[int]*Hierarchy)
	devices := make(map[uint64]int)

	for _, c := range d.Controllers {
		if !c.Enabled || c.Version != 1 {
			continue
		}

		if c.Hierarchy <= 0 || c.Mount == "" {
			return nil, fmt.Errorf(
				"invalid hierarchy for %s", c.Name,
			)
		}

		device, err := validateFilesystem(c.Mount, 1)
		if err != nil {
			return nil, err
		}

		if id, exists := devices[device]; exists &&
			id != c.Hierarchy {
			return nil, fmt.Errorf(
				"conflicting hierarchy device: %s",
				c.Mount,
			)
		}

		devices[device] = c.Hierarchy

		h, exists := groups[c.Hierarchy]

		if !exists {
			h = &Hierarchy{
				ID:          c.Hierarchy,
				Mount:       c.Mount,
				Device:      device,
				Controllers: []string{},
			}

			groups[c.Hierarchy] = h
		}

		if h.Device != device {
			return nil, fmt.Errorf(
				"inconsistent hierarchy %d",
				c.Hierarchy,
			)
		}

		h.Controllers = append(h.Controllers, c.Name)
	}

	result := make([]Hierarchy, 0, len(groups))

	for _, h := range groups {
		sort.Strings(h.Controllers)
		result = append(result, *h)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result, nil
}
