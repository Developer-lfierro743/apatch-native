package main

import (
	"fmt"
	"net"
	"strings"
)

func mutateMappings(
	command string,
	current []Mapping,
) ([]Mapping, error) {

	fields := strings.Fields(command)

	if len(fields) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	next := append([]Mapping(nil), current...)

	switch fields[0] {

	case "ADD":
		if len(fields) < 2 || len(fields) > 3 {
			return nil, fmt.Errorf(
				"usage: ADD GUEST:HOST [BIND_ADDRESS]",
			)
		}

		parts := strings.Split(fields[1], ":")

		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid port mapping")
		}

		guest, err := validPort(parts[0])
		if err != nil {
			return nil, err
		}

		host, err := validPort(parts[1])
		if err != nil {
			return nil, err
		}

		bind := hostIP

		if len(fields) == 3 {
			ip := net.ParseIP(fields[2])

			if ip == nil || ip.To4() == nil {
				return nil, fmt.Errorf("invalid IPv4 bind address")
			}

			bind = ip.To4().String()
		}

		for _, mapping := range next {
			if mapping.Host == host {
				return nil, fmt.Errorf(
					"host port already configured: %d", host,
				)
			}
		}

		next = append(next, Mapping{
			Guest: guest,
			Host:  host,
			Bind:  bind,
		})

	case "REMOVE":
		if len(fields) != 2 {
			return nil, fmt.Errorf("usage: REMOVE HOST")
		}

		host, err := validPort(fields[1])
		if err != nil {
			return nil, err
		}

		for i, mapping := range next {
			if mapping.Host == host {
				return append(next[:i], next[i+1:]...), nil
			}
		}

		return nil, fmt.Errorf(
			"host port not configured: %d", host,
		)

	default:
		return nil, fmt.Errorf("unsupported mutation")
	}

	return next, nil
}
