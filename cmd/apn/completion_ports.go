package main

import (
	"fmt"
	"sort"
)

func completePublishedPorts() error {
	response, err := managedPortRequest("STATUS")
	if err != nil {
		return err
	}

	if !response.OK {
		return fmt.Errorf("%s", response.Message)
	}

	ports := make([]int, 0, len(response.Ports))
	seen := make(map[int]bool)

	for _, mapping := range response.Ports {
		if mapping.Host < 1 || mapping.Host > 65535 {
			continue
		}

		if !seen[mapping.Host] {
			ports = append(ports, mapping.Host)
			seen[mapping.Host] = true
		}
	}

	sort.Ints(ports)

	for _, port := range ports {
		fmt.Println(port)
	}

	return nil
}
