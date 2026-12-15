package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func runCheck(args []string) error {
	jsonOutput := false

	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "--json":
		jsonOutput = true
	default:
		return fmt.Errorf("invalid check arguments")
	}

	d, err := discover()
	if err != nil {
		return err
	}

	capabilities := inspectCapabilities(d)

	if jsonOutput {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(capabilities)
	}

	fmt.Println("APatch Native Resource Capabilities")
	fmt.Printf("Backend: %s\n\n", d.Mode)

	for _, c := range capabilities {
		status := "ABSENT"
		if c.Present {
			status = "PRESENT"
		}

		fmt.Printf("[%s] %s\n", status, c.Path)
	}

	return nil
}
