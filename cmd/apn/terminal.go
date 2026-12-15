package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	reset  = "\x1b[0m"
	bold   = "\x1b[1m"
	dim    = "\x1b[2m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
	white  = "\x1b[37m"
)

var noColor bool

type windowSize struct {
	Rows   uint16
	Cols   uint16
	Xpixel uint16
	Ypixel uint16
}

func terminalSize() (windowSize, bool) {
	var size windowSize

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
	)

	return size, errno == 0
}

func colorEnabled() bool {
	if noColor {
		return false
	}

	if _, exists := os.LookupEnv("NO_COLOR"); exists {
		return false
	}

	if os.Getenv("TERM") == "dumb" {
		return false
	}

	_, ok := terminalSize()
	return ok
}

func paint(style, text string) string {
	if !colorEnabled() {
		return text
	}

	return style + text + reset
}

func heading(text string) {
	fmt.Println()
	fmt.Println(paint(bold+cyan, text))
}

func banner(subtitle string) {
	fmt.Println(paint(bold+cyan,
		"APatch Native"))
	fmt.Println(paint(dim,
		version+" · "+subtitle))
}

func field(label, value string) {
	if terminalWidth() < 40 {
		fmt.Printf("  %s\n    %s\n", label, value)
		return
	}

	fmt.Printf("  %-*s %s\n", labelWidth(), label, value)
}

func success(text string) {
	fmt.Println(paint(green, "✓ "+text))
}

func warning(text string) {
	fmt.Println(paint(yellow, "! "+text))
}

func statusValue(value string) string {
	switch value {
	case "ACTIVE", "RUNNING", "PRESENT":
		return paint(green, "● "+value)

	case "STOPPED", "ABSENT", "NOT RUNNING":
		return paint(dim, "○ "+value)

	case "INVALID PID", "UNKNOWN", "EMPTY":
		return paint(yellow, "● "+value)

	default:
		return value
	}
}
