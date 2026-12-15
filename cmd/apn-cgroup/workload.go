package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type ProbeMetrics struct {
	MemoryBytes uint64
	PeakBytes   uint64
	Periods     uint64
	Throttled   uint64
	ThrottleNS  uint64
}

func readUintControl(path string) (uint64, error) {
	value, err := readControl(path)
	if err != nil {
		return 0, err
	}

	return strconv.ParseUint(value, 10, 64)
}

func collectProbeMetrics(groups []string) (ProbeMetrics, error) {
	var result ProbeMetrics

	for _, group := range groups {
		memory := filepath.Join(group, "memory.usage_in_bytes")

		if _, err := os.Stat(memory); err == nil {
			result.MemoryBytes, err = readUintControl(memory)
			if err != nil {
				return result, err
			}

			result.PeakBytes, err = readUintControl(
				filepath.Join(group, "memory.max_usage_in_bytes"),
			)
			if err != nil {
				return result, err
			}
		} else if !os.IsNotExist(err) {
			return result, err
		}

		cpu := filepath.Join(group, "cpu.stat")

		if _, err := os.Stat(cpu); err == nil {
			data, err := readControl(cpu)
			if err != nil {
				return result, err
			}

			for _, line := range strings.Split(data, "\n") {
				fields := strings.Fields(line)

				if len(fields) != 2 {
					continue
				}

				value, err := strconv.ParseUint(fields[1], 10, 64)
				if err != nil {
					return result, err
				}

				switch fields[0] {
				case "nr_periods":
					result.Periods = value
				case "nr_throttled":
					result.Throttled = value
				case "throttled_time":
					result.ThrottleNS = value
				}
			}
		} else if !os.IsNotExist(err) {
			return result, err
		}
	}

	return result, nil
}

func verifyWorkerMembership(pid int, groups []string) error {
	for _, group := range groups {
		members, err := readControl(
			filepath.Join(group, "cgroup.procs"),
		)
		if err != nil {
			return err
		}

		found := false

		for _, member := range strings.Fields(members) {
			if member == strconv.Itoa(pid) {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf(
				"worker %d missing from %s",
				pid, group,
			)
		}

		fmt.Printf("MEMBERSHIP VERIFIED: %d -> %s\n",
			pid, group)
	}

	return nil
}

func probeWorkload(groups []string) error {
	if len(groups) == 0 {
		return fmt.Errorf("no workload groups")
	}

	for _, group := range groups {
		if _, err := validateFilesystem(group, 1); err != nil {
			return err
		}
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}

	const script = `
set -eu

worker="$1"
shift

for group in "$@"; do
    echo 0 > "$group/cgroup.procs"
done

echo "WORKER_PLACEMENT_COMPLETE"
cat /proc/$$/cgroup

exec "$worker" _stress-worker
`

	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Second,
	)
	defer cancel()

	args := []string{
		"-c", script, "apn-worker", executable,
	}
	args = append(args, groups...)

	cmd := exec.CommandContext(
		ctx,
		"/system/bin/sh",
		args...,
	)

	cmd.Env = []string{
		"PATH=/system/bin:/system/xbin",
		"APN_TEST_WORKER_FAILURE=" +
			os.Getenv("APN_TEST_WORKER_FAILURE"),
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	cmd.Cancel = func() error {
		err := syscall.Kill(
			-cmd.Process.Pid,
			syscall.SIGKILL,
		)

		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}

		return err
	}

	cmd.WaitDelay = 3 * time.Second

	baseline, err := collectProbeMetrics(groups)
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	fmt.Printf("SUPERVISED_WORKER_PID=%d\n",
		cmd.Process.Pid)

	done := make(chan error, 1)

	go func() {
		done <- cmd.Wait()
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	verified := false
	var maxLiveMemory uint64

	for {
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("worker failed: %w", err)
			}

			final, err := collectProbeMetrics(groups)
			if err != nil {
				return err
			}

			fmt.Println("=== Final resource accounting ===")
			fmt.Printf("MAX_LIVE_MEMORY_BYTES=%d\n", maxLiveMemory)
			fmt.Printf("PEAK_MEMORY_BYTES=%d\n", final.PeakBytes)
			fmt.Printf("CPU_PERIODS=%d\n", final.Periods)
			fmt.Printf("CPU_THROTTLED=%d\n", final.Throttled)
			fmt.Printf("CPU_THROTTLED_NS=%d\n", final.ThrottleNS)

			if !verified {
				return fmt.Errorf("membership was not verified")
			}

			if maxLiveMemory < 32*1024*1024 {
				return fmt.Errorf("expected live memory allocation not observed")
			}

			if final.Throttled <= baseline.Throttled {
				return fmt.Errorf("CPU throttling was not observed")
			}

			if final.ThrottleNS <= baseline.ThrottleNS {
				return fmt.Errorf("CPU throttling time did not increase")
			}

			for _, group := range groups {
				members, err := readControl(
					filepath.Join(group, "cgroup.procs"),
				)
				if err != nil {
					return err
				}

				if members != "" {
					return fmt.Errorf(
						"group still populated: %s", group,
					)
				}

				fmt.Printf("EMPTY AFTER WORKLOAD: %s\n", group)
			}

			fmt.Println("APN_MEMORY_ACCOUNTING_VERIFIED")
			fmt.Println("APN_CPU_THROTTLING_VERIFIED")
			fmt.Println("APN_WORKLOAD_EXECUTION_COMPLETE")

			return nil

		case <-ticker.C:
			if !verified {
				if err := verifyWorkerMembership(
					cmd.Process.Pid, groups,
				); err != nil {
					cancel()
					<-done
					return err
				}

				verified = true
			}

			metrics, err := collectProbeMetrics(groups)
			if err != nil {
				cancel()
				<-done
				return err
			}

			if metrics.MemoryBytes > maxLiveMemory {
				maxLiveMemory = metrics.MemoryBytes
			}

			fmt.Printf(
				"LIVE: memory=%.2f MiB peak=%.2f MiB periods=%d throttled=%d\n",
				float64(metrics.MemoryBytes)/(1024*1024),
				float64(metrics.PeakBytes)/(1024*1024),
				metrics.Periods,
				metrics.Throttled,
			)

		case <-ctx.Done():
			<-done
			return ctx.Err()
		}
	}
}
