package main

import (
	"fmt"
	"strings"
)

func repairRoute(u Uplink) error {
	if !validTable.MatchString(u.Table) ||
		u.Table == "main" ||
		u.Table == "local" ||
		u.Table == "default" {
		return fmt.Errorf("unsafe routing table: %s", u.Table)
	}

	out, err := rootCommand(
		"/system/bin/ip -4 rule show",
	)
	if err != nil {
		return err
	}

	var oldTable string

	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)

		if len(fields) == 0 || fields[0] != "8990:" {
			continue
		}

		if len(fields) != 7 ||
			fields[1] != "from" ||
			fields[2] != "10.200.1.2" ||
			fields[3] != "iif" ||
			fields[4] != "veth-ubuntu0" ||
			fields[5] != "lookup" ||
			oldTable != "" {
			return fmt.Errorf("unexpected rule 8990")
		}

		oldTable = fields[6]
	}

	if oldTable == "" {
		_, err := rootCommand(fmt.Sprintf("/system/bin/ip -4 rule add pref 8990 from 10.200.1.2/32 iif veth-ubuntu0 lookup %s", u.Table))
		return err
	}
	if !validTable.MatchString(oldTable) {
		return fmt.Errorf("missing or invalid existing rule")
	}

	if oldTable == u.Table {
		return nil
	}

	fmt.Printf("Updating routing: %s -> %s\n",
		oldTable, u.Table)

	_, err = rootCommand(fmt.Sprintf(
		"/system/bin/ip -4 rule add pref 8990 "+
			"from 10.200.1.2/32 iif veth-ubuntu0 lookup %s",
		u.Table,
	))
	if err != nil {
		return err
	}

	_, err = rootCommand(fmt.Sprintf(
		"/system/bin/ip -4 rule del pref 8990 "+
			"from 10.200.1.2/32 iif veth-ubuntu0 lookup %s",
		oldTable,
	))
	if err != nil {
		return fmt.Errorf("old rule cleanup failed: %w", err)
	}

	out, err = rootCommand(
		"/system/bin/ip -4 route get 1.1.1.1 " +
			"from 10.200.1.2 iif veth-ubuntu0",
	)

	if err != nil ||
		!strings.Contains(" "+out+" ", " dev "+u.Interface+" ") {
		_, restoreErr := rootCommand(fmt.Sprintf(
			"/system/bin/ip -4 rule add pref 8990 "+
				"from 10.200.1.2/32 iif veth-ubuntu0 lookup %s",
			oldTable,
		))
		if restoreErr != nil {
			return fmt.Errorf("rollback failed: %w", restoreErr)
		}

		_, cleanupErr := rootCommand(fmt.Sprintf(
			"/system/bin/ip -4 rule del pref 8990 "+
				"from 10.200.1.2/32 iif veth-ubuntu0 lookup %s",
			u.Table,
		))
		if cleanupErr != nil {
			return fmt.Errorf("rollback cleanup failed: %w", cleanupErr)
		}

		return fmt.Errorf("route verification failed; previous rule restored")
	}

	fmt.Println("Routing rule updated and verified")
	return nil
}
