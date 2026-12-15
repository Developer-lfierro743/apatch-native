package main

import "fmt"

type Diagnostic struct {
	Name   string
	Level  string
	Detail string
}

func doctor() error {
	banner("System Diagnostics")

	s, err := collectStatus()
	if err != nil {
		return err
	}

	checks := []Diagnostic{}

	check := func(name string, ok bool, detail string) {
		level := "PASS"
		if !ok {
			level = "WARN"
		}

		checks = append(checks, Diagnostic{
			Name: name, Level: level, Detail: detail,
		})
	}

	check("ARM64 architecture",
		s.Architecture == "aarch64",
		s.Architecture)

	check("Module detected",
		s.Module != "UNKNOWN",
		s.Module)

	check("Version consistency",
		s.CLI == s.Module,
		s.CLI+" / "+s.Module)

	check("SELinux enforcing",
		s.SELinux == "Enforcing",
		s.SELinux)

	check("Runtime supervisor",
		s.Supervisor == "RUNNING",
		s.Supervisor)

	check("Memory information",
		s.MemTotal > 0 &&
			s.MemAvailable <= s.MemTotal,
		fmt.Sprintf("%.2f GiB total", gib(s.MemTotal)))

	switch s.Container {
	case "ACTIVE":
		check("Container networking",
			s.Network == "PRESENT",
			s.Network)

		check("Port daemon process",
			s.PortDaemon == "RUNNING",
			s.PortDaemon)

		response, err := managedPortRequest("STATUS")

		if err != nil {
			check("Port control socket", false, err.Error())
		} else {
			check("Port control socket",
				response.OK,
				response.Message)
		}

		check("Ubuntu SSH readiness",
			sshReady(),
			sshAddress)

	case "STOPPED":
		checks = append(checks, Diagnostic{
			Name:   "Container runtime",
			Level:  "SKIP",
			Detail: "Ubuntu is stopped",
		})

		check("Network cleanup",
			s.Network == "ABSENT",
			s.Network)

		check("Port daemon cleanup",
			s.PortDaemon == "NOT RUNNING",
			s.PortDaemon)

	default:
		check("Container state", false, s.Container)
	}

	heading("DIAGNOSTIC RESULTS")
	fmt.Println()

	passed, warnings, skipped := 0, 0, 0

	for _, c := range checks {
		var badge string

		switch c.Level {
		case "PASS":
			badge = paint(green, "PASS")
			passed++
		case "SKIP":
			badge = paint(dim, "SKIP")
			skipped++
		default:
			badge = paint(yellow, "WARN")
			warnings++
		}

		fmt.Printf("  [%s] %-25s %s\n",
			badge, c.Name, c.Detail)
	}

	heading("SUMMARY")

	field("Passed", paint(green, fmt.Sprint(passed)))
	field("Warnings", fmt.Sprint(warnings))
	field("Skipped", fmt.Sprint(skipped))

	fmt.Println()

	if warnings == 0 {
		success("All applicable diagnostics passed")
	} else {
		warning("Some diagnostics require attention")
	}

	return nil
}
