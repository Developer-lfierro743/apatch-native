package main

func terminalWidth() int {
	size, ok := terminalSize()

	if !ok || size.Cols == 0 {
		return 80
	}

	return int(size.Cols)
}

func compactLayout() bool {
	return terminalWidth() < 80
}

func adaptiveBarWidth() int {
	width := terminalWidth() / 4

	if width < 8 {
		return 8
	}

	if width > 40 {
		return 40
	}

	return width
}

func labelWidth() int {
	width := terminalWidth()

	switch {
	case width < 40:
		return 12
	case width < 60:
		return 15
	default:
		return 19
	}
}
