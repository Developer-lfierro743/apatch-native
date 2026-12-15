package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type ResourceSample struct {
	Timestamp time.Time         `json:"timestamp"`
	Values    map[string]string `json:"values"`
}

type ResourceRates struct {
	HostCPU      *float64 `json:"host_cpu_percent"`
	ContainerCPU *float64 `json:"container_cpu_percent"`
	Upload       *float64 `json:"upload_bytes_per_second"`
	Download     *float64 `json:"download_bytes_per_second"`
}

func collectResources(ctx context.Context) (ResourceSample, error) {
	s := ResourceSample{
		Values: make(map[string]string),
	}

	cmd := exec.CommandContext(ctx, "su", "-c", `
CG=/sys/fs/cgroup/apatch-native
NET=/sys/class/net/veth-ubuntu0

printf 'host_cpu=%s\n' "$(head -n 1 /proc/stat)"
printf 'load=%s\n' "$(cat /proc/loadavg)"
printf 'online_cpus=%s\n' "$(cat /sys/devices/system/cpu/online)"

awk '
/^(MemTotal|MemAvailable|SwapTotal|SwapFree):/ {
    sub(/:$/, "", $1)
    print $1 "=" $2
}' /proc/meminfo

read_metric() {
    if [ -r "$2" ]; then
        value=$(cat "$2" 2>/dev/null) &&
            printf '%s=%s\n' "$1" "$value"
    fi
    return 0
}

if [ ! -d "$CG" ]; then
    echo container=STOPPED
elif grep -q '^populated 1$' "$CG/cgroup.events"; then
    echo container=ACTIVE

    read_metric cgroup_id "$CG/cgroup.type"
    printf 'cgroup_inode=%s\n' "$(stat -c %i "$CG")"

    awk '$1 == "usage_usec" {
        print "container_cpu=" $2
    }' "$CG/cpu.stat"

    read_metric memory_current "$CG/memory.current"
    read_metric memory_max "$CG/memory.max"
    read_metric pids_current "$CG/pids.current"

    printf 'processes=%s\n' "$(
        find "$CG" -name cgroup.procs \
            -exec cat {} + 2>/dev/null |
            sort -u | wc -l
    )"

    printf 'threads=%s\n' "$(
        find "$CG" -name cgroup.threads \
            -exec cat {} + 2>/dev/null |
            sort -u | wc -l
    )"
else
    echo container=UNKNOWN
fi

read_metric ifindex "$NET/ifindex"
read_metric upload "$NET/statistics/rx_bytes"
read_metric download "$NET/statistics/tx_bytes"
`)

	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	s.Timestamp = time.Now()

	if err != nil {
		return s, fmt.Errorf("resource collection failed: %w", err)
	}

	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(value) != "" {
			s.Values[key] = strings.TrimSpace(value)
		}
	}

	if s.Values["host_cpu"] == "" {
		return s, fmt.Errorf("host CPU information unavailable")
	}

	return s, nil
}

func metric(s ResourceSample, key string) (uint64, bool) {
	value, err := strconv.ParseUint(s.Values[key], 10, 64)
	return value, err == nil
}

func cpuCounters(s ResourceSample) (uint64, uint64, bool) {
	fields := strings.Fields(s.Values["host_cpu"])

	if len(fields) < 9 || fields[0] != "cpu" {
		return 0, 0, false
	}

	var total, idle uint64

	for i := 1; i <= 8; i++ {
		value, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return 0, 0, false
		}

		total += value

		if i == 4 || i == 5 {
			idle += value
		}
	}

	return total, idle, true
}

func counterRate(a, b ResourceSample, key string) *float64 {
	old, ok1 := metric(a, key)
	current, ok2 := metric(b, key)

	elapsed := b.Timestamp.Sub(a.Timestamp).Seconds()

	if !ok1 || !ok2 || current < old || elapsed <= 0 {
		return nil
	}

	value := float64(current-old) / elapsed
	return &value
}

func calculateRates(a, b ResourceSample) ResourceRates {
	var rates ResourceRates

	t1, i1, ok1 := cpuCounters(a)
	t2, i2, ok2 := cpuCounters(b)

	if ok1 && ok2 && t2 > t1 && i2 >= i1 {
		total := t2 - t1
		idle := i2 - i1

		if idle <= total {
			value := 100 * float64(total-idle) / float64(total)
			rates.HostCPU = &value
		}
	}

	if a.Values["cgroup_inode"] != "" &&
		a.Values["cgroup_inode"] == b.Values["cgroup_inode"] {

		if rate := counterRate(a, b, "container_cpu"); rate != nil {
			value := *rate / 10000
			rates.ContainerCPU = &value
		}
	}

	if a.Values["ifindex"] != "" &&
		a.Values["ifindex"] == b.Values["ifindex"] {

		rates.Upload = counterRate(a, b, "upload")
		rates.Download = counterRate(a, b, "download")
	}

	return rates
}

func metricText(s ResourceSample, key string) string {
	if value := s.Values[key]; value != "" {
		return value
	}

	return paint(dim, "Unavailable")
}

func byteText(value float64) string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	index := 0

	for value >= 1024 && index < len(units)-1 {
		value /= 1024
		index++
	}

	return fmt.Sprintf("%.2f %s", value, units[index])
}

func rateText(value *float64) string {
	if value == nil {
		return paint(dim, "Unavailable")
	}

	return byteText(*value) + "/s"
}

func percentText(value *float64) string {
	if value == nil {
		return paint(dim, "Unavailable")
	}

	return fmt.Sprintf("%.1f%%", *value)
}

func renderResources(s ResourceSample, rates ResourceRates) {
	banner("Resource Monitor")

	heading("HOST RESOURCES")

	field("CPU utilization", percentText(rates.HostCPU))
	field("Online CPUs", metricText(s, "online_cpus"))

	load := strings.Fields(s.Values["load"])
	if len(load) >= 3 {
		field("Load average", strings.Join(load[:3], " / "))
	}

	fmt.Println()

	total, totalOK := metric(s, "MemTotal")
	available, availableOK := metric(s, "MemAvailable")

	if totalOK && availableOK {
		usageBar("RAM", total, available)
	} else {
		field("RAM", "Unavailable")
	}

	fmt.Println()

	swap, swapOK := metric(s, "SwapTotal")
	free, freeOK := metric(s, "SwapFree")

	if swapOK && freeOK {
		usageBar("Swap", swap, free)
	} else {
		field("Swap", "Unavailable")
	}

	heading("CONTAINER RESOURCES")

	field("State", statusValue(s.Values["container"]))
	field("CPU utilization", percentText(rates.ContainerCPU))
	field("Processes", metricText(s, "processes"))
	field("Threads", metricText(s, "threads"))

	if value, ok := metric(s, "memory_current"); ok {
		field("Memory", byteText(float64(value)))
	} else {
		field("Memory", paint(dim, "Unavailable"))
	}

	switch s.Values["memory_max"] {
	case "max":
		field("Memory limit", "Unlimited")
	case "":
		field("Memory limit", paint(dim, "Unavailable"))
	default:
		if value, ok := metric(s, "memory_max"); ok {
			field("Memory limit", byteText(float64(value)))
		}
	}

	heading("NETWORK")

	field("Upload", rateText(rates.Upload))
	field("Download", rateText(rates.Download))

	if value, ok := metric(s, "upload"); ok {
		field("Total uploaded", byteText(float64(value)))
	}

	if value, ok := metric(s, "download"); ok {
		field("Total downloaded", byteText(float64(value)))
	}

	fmt.Println()
	fmt.Println(paint(dim,
		"Container CPU: 100% = one CPU core"))
	fmt.Println()
}

func statsCommand(args []string) error {
	live := false
	asJSON := false
	interval := 2 * time.Second

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--live":
			live = true

		case "--json":
			asJSON = true

		case "--interval":
			i++
			if i >= len(args) {
				return fmt.Errorf("missing interval")
			}

			seconds, err := strconv.Atoi(args[i])
			if err != nil || seconds < 1 || seconds > 60 {
				return fmt.Errorf("interval must be 1-60 seconds")
			}

			interval = time.Duration(seconds) * time.Second

		default:
			return fmt.Errorf("unknown stats option: %s", args[i])
		}
	}

	if live && !asJSON {
		if _, ok := terminalSize(); !ok {
			return fmt.Errorf("live display requires a terminal; use --json")
		}
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	if live && !asJSON {
		fmt.Print("\x1b[?1049h\x1b[?25l")
		defer fmt.Print("\x1b[?25h\x1b[?1049l")
	}

	previous, err := collectResources(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		current, err := collectResources(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		rates := calculateRates(previous, current)

		if asJSON {
			output := struct {
				Sample ResourceSample `json:"sample"`
				Rates  ResourceRates  `json:"rates"`
			}{
				Sample: current,
				Rates:  rates,
			}

			if err := json.NewEncoder(os.Stdout).Encode(output); err != nil {
				return err
			}
		} else {
			if live {
				fmt.Print("\x1b[2J\x1b[H")
			}

			renderResources(current, rates)

			if live {
				fmt.Println(paint(dim,
					fmt.Sprintf("Refresh: %s · Ctrl+C to exit", interval)))
			}
		}

		if !live {
			return nil
		}

		previous = current
	}
}
