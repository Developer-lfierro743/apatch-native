package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

func stressWorker() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("root privileges required")
	}

	if os.Getenv("APN_TEST_WORKER_FAILURE") == "1" {
		return fmt.Errorf("controlled stress worker failure")
	}

	runtime.GOMAXPROCS(1)

	const size = 32 * 1024 * 1024

	data := make([]byte, size)

	for i := 0; i < len(data); i += 4096 {
		data[i] = 1
	}

	fmt.Printf("STRESS_PID=%d\n", os.Getpid())
	fmt.Printf("ALLOCATED_BYTES=%d\n", len(data))

	membership, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return err
	}

	fmt.Print(string(membership))

	deadline := time.Now().Add(8 * time.Second)

	var iterations uint64

	for time.Now().Before(deadline) {
		for i := 0; i < len(data); i += 4096 {
			data[i]++
		}

		iterations++
	}

	runtime.KeepAlive(data)

	fmt.Printf("ITERATIONS=%d\n", iterations)
	fmt.Println("APN_STRESS_WORKER_COMPLETE")

	return nil
}
