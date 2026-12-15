package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func runValidate(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("invalid validate arguments")
	}

	d, err := discover()
	if err != nil {
		return err
	}

	hierarchies, err := validatedV1Hierarchies(d)
	if err != nil {
		return err
	}

	var v2Device uint64

	if d.V2Mount != "" {
		v2Device, err = validateFilesystem(d.V2Mount, 2)
		if err != nil {
			return err
		}
	}

	result := struct {
		Mode        string      `json:"mode"`
		Hierarchies []Hierarchy `json:"v1_hierarchies"`
		V2Mount     string      `json:"v2_mount"`
		V2Device    uint64      `json:"v2_device"`
	}{
		Mode:        d.Mode,
		Hierarchies: hierarchies,
		V2Mount:     d.V2Mount,
		V2Device:    v2Device,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	return encoder.Encode(result)
}
