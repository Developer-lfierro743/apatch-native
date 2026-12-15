package main

import (
	"fmt"
	"strings"
)

func gib(kib uint64) float64 {
	return float64(kib) / 1048576
}

func usageBar(label string, total, available uint64) {
	if total == 0 {
		field(label, "Unavailable")
		return
	}

	if available > total {
		available = total
	}

	used := total - available
	ratio := float64(used) / float64(total)
	percent := ratio * 100

	width := adaptiveBarWidth()

	filled := int(ratio*float64(width) + 0.5)

	style := green

	switch {
	case percent >= 90:
		style = red
	case percent >= 75:
		style = yellow
	}

	bar := paint(style, strings.Repeat("█", filled)) +
		paint(dim, strings.Repeat("░", width-filled))

	fmt.Printf("  %-6s %s %5.1f%%\n",
		label, bar, percent)

	fmt.Printf("         %.2f GiB / %.2f GiB\n",
		gib(used), gib(total))
}
