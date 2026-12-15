package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
)

func persistMappings(path string, mappings []Mapping) error {
	directory := filepath.Dir(path)

	f, err := os.CreateTemp(directory, ".ports-*.tmp")
	if err != nil {
		return err
	}

	temporary := f.Name()

	defer os.Remove(temporary)
	defer f.Close()

	if err := f.Chmod(0600); err != nil {
		return err
	}

	ordered := append([]Mapping(nil), mappings...)

	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].Host < ordered[j].Host
	})

	if _, err := fmt.Fprintln(f,
		"# APatch Native managed port configuration",
	); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(f,
		"# Format: GUEST:HOST BIND_ADDRESS",
	); err != nil {
		return err
	}

	for _, mapping := range ordered {
		if _, err := fmt.Fprintf(
			f,
			"%d:%d %s\n",
			mapping.Guest,
			mapping.Host,
			mapping.Bind,
		); err != nil {
			return err
		}
	}

	if err := f.Sync(); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	dir, err := os.Open(directory)
	if err != nil {
		return err
	}
	defer dir.Close()

	if err := os.Rename(temporary, path); err != nil {
		return err
	}

	// Rename is the persistence commit point.
	// A directory sync failure must not trigger runtime rollback.
	if err := dir.Sync(); err != nil {
		log.Printf(
			"WARNING: configuration durability uncertain: %v",
			err,
		)
	}

	return nil
}
