package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Controller struct {
	Name      string `json:"name"`
	Hierarchy int    `json:"hierarchy"`
	Groups    int    `json:"groups"`
	Enabled   bool   `json:"enabled"`
	Mount     string `json:"mount,omitempty"`
	Version   int    `json:"version,omitempty"`
}

type Discovery struct {
	Mode          string       `json:"mode"`
	V2Mount       string       `json:"v2_mount,omitempty"`
	V2Controllers []string     `json:"v2_controllers"`
	Controllers   []Controller `json:"controllers"`
}

func decodeMountPath(value string) string {
	return strings.NewReplacer(
		`\040`, " ",
		`\011`, "\t",
		`\012`, "\n",
		`\134`, `\`,
	).Replace(value)
}

func discover() (Discovery, error) {
	result := Discovery{
		Mode:          "limited",
		Controllers:   []Controller{},
		V2Controllers: []string{},
	}

	f, err := os.Open("/proc/cgroups")
	if err != nil {
		return result, err
	}
	defer f.Close()

	controllers := make(map[string]Controller)

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 4 {
			continue
		}

		hierarchy, err1 := strconv.Atoi(fields[1])
		groups, err2 := strconv.Atoi(fields[2])

		if err1 != nil || err2 != nil {
			return result, fmt.Errorf(
				"invalid controller record: %s", line,
			)
		}

		controllers[fields[0]] = Controller{
			Name:      fields[0],
			Hierarchy: hierarchy,
			Groups:    groups,
			Enabled:   fields[3] == "1",
		}
	}

	if err := scanner.Err(); err != nil {
		return result, err
	}

	mounts, err := os.Open("/proc/1/mountinfo")
	if err != nil {
		return result, err
	}
	defer mounts.Close()

	scanner = bufio.NewScanner(mounts)
	scanner.Buffer(make([]byte, 65536), 1024*1024)

	hasV1 := false
	hasV2 := false

	for scanner.Scan() {
		left, right, ok := strings.Cut(
			scanner.Text(), " - ",
		)
		if !ok {
			continue
		}

		before := strings.Fields(left)
		after := strings.Fields(right)

		if len(before) < 6 || len(after) < 3 {
			continue
		}

		root := decodeMountPath(before[3])
		path := decodeMountPath(before[4])

		// Ignore partial subtree mounts.
		if root != "/" {
			continue
		}

		switch after[0] {
		case "cgroup":
			hasV1 = true

			for _, name := range strings.Split(after[2], ",") {
				c, exists := controllers[name]

				if !exists || !c.Enabled || c.Hierarchy == 0 {
					continue
				}

				c.Mount = path
				c.Version = 1
				controllers[name] = c
			}

		case "cgroup2":
			hasV2 = true

			if result.V2Mount != "" && result.V2Mount != path {
				return result, fmt.Errorf(
					"multiple full cgroup2 mounts detected",
				)
			}

			result.V2Mount = path
		}
	}

	if err := scanner.Err(); err != nil {
		return result, err
	}

	if hasV2 {
		data, err := os.ReadFile(
			result.V2Mount + "/cgroup.controllers",
		)
		if err != nil {
			return result, err
		}

		result.V2Controllers = strings.Fields(string(data))

		for _, name := range result.V2Controllers {
			c := controllers[name]
			c.Name = name
			c.Enabled = true
			c.Mount = result.V2Mount
			c.Version = 2
			controllers[name] = c
		}
	}

	switch {
	case hasV1 && hasV2:
		result.Mode = "hybrid"
	case hasV2:
		result.Mode = "unified"
	case hasV1:
		result.Mode = "legacy"
	}

	for _, controller := range controllers {
		result.Controllers = append(
			result.Controllers, controller,
		)
	}

	sort.Slice(result.Controllers, func(i, j int) bool {
		return result.Controllers[i].Name <
			result.Controllers[j].Name
	})

	sort.Strings(result.V2Controllers)

	return result, nil
}
