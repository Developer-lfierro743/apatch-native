//go:build !apn_faulttest

package main

const resourceGroupName = "apatch-native"
const resourceStatePath = resourceRuntimeDir + "/cgroup-state.json"
const resourceProbeStatePath = resourceRuntimeDir + "/cgroup-state.probe.json"
const resourceBuildMode = "production"

const pidStatePath = resourceRuntimeDir + "/pids-state.json"
