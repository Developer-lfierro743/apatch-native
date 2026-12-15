//go:build apn_faulttest

package main

const resourceGroupName = "apn-faulttest"
const resourceStatePath = resourceRuntimeDir + "/cgroup-state.faulttest.json"
const resourceProbeStatePath = resourceRuntimeDir + "/cgroup-state.faulttest.probe.json"
const resourceBuildMode = "experimental"

const pidStatePath = resourceRuntimeDir + "/pids-state.faulttest.json"
