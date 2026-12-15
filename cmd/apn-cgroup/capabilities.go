package main

import (
	"os"
	"path/filepath"
)

type Capability struct {
	Controller string `json:"controller"`
	Interface  string `json:"interface"`
	Path       string `json:"path"`
	Present    bool   `json:"present"`
}

func inspectCapabilities(d Discovery) []Capability {
	result := []Capability{}

	interfaces := map[string][]string{
		"memory": {
			"memory.usage_in_bytes",
			"memory.limit_in_bytes",
			"memory.max_usage_in_bytes",
			"memory.memsw.usage_in_bytes",
			"memory.use_hierarchy",
			"memory.failcnt",
		},
		"cpu": {
			"cpu.cfs_period_us",
			"cpu.cfs_quota_us",
			"cpu.shares",
			"cpu.stat",
		},
		"cpuacct": {
			"cpuacct.usage",
			"cpuacct.stat",
		},
		"cpuset": {
			"cpus",
			"mems",
			"effective_cpus",
			"effective_mems",
			"cpuset.cpus",
			"cpuset.mems",
			"cpuset.effective_cpus",
			"cpuset.effective_mems",
		},
		"blkio": {
			"blkio.bfq.weight",
			"blkio.bfq.io_service_bytes",
			"blkio.weight",
			"blkio.throttle.read_bps_device",
			"blkio.throttle.write_bps_device",
		},
		"pids": {
			"pids.current",
			"pids.max",
		},
	}

	for _, c := range d.Controllers {
		if !c.Enabled || c.Version != 1 || c.Mount == "" {
			continue
		}

		for _, name := range interfaces[c.Name] {
			path := filepath.Join(c.Mount, name)
			_, err := os.Stat(path)

			result = append(result, Capability{
				Controller: c.Name,
				Interface:  name,
				Path:       path,
				Present:    err == nil,
			})
		}
	}

	if d.V2Mount != "" {
		for _, name := range []string{
			"cgroup.controllers",
			"cgroup.subtree_control",
			"cgroup.procs",
			"cgroup.events",
		} {
			path := filepath.Join(d.V2Mount, name)
			_, err := os.Stat(path)

			result = append(result, Capability{
				Controller: "cgroup2",
				Interface:  name,
				Path:       path,
				Present:    err == nil,
			})
		}
	}

	return result
}
