package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func errorColorEnabled() bool {
	if noColor || os.Getenv("TERM") == "dumb" {
		return false
	}

	if _, exists := os.LookupEnv("NO_COLOR"); exists {
		return false
	}

	var size windowSize

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stderr.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
	)

	return errno == 0
}

func renderError(err error) {
	label := "Error:"

	if errorColorEnabled() {
		label = bold + red + label + reset
	}

	fmt.Fprintln(os.Stderr, label, err)
}
