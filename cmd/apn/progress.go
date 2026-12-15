package main

import (
	"fmt"
	"strings"
	"time"
)

type LifecycleProgress struct {
	started time.Time
	total   int
	done    int
	frame   int
	visible bool
}

var spinnerFrames = []string{
	"⠋", "⠙", "⠹", "⠸", "⠼",
	"⠴", "⠦", "⠧", "⠇", "⠏",
}

func newProgress(total int) *LifecycleProgress {
	return &LifecycleProgress{
		started: time.Now(),
		total:   total,
		visible: colorEnabled(),
	}
}

func (p *LifecycleProgress) elapsed() string {
	return fmt.Sprintf("%.1fs",
		time.Since(p.started).Seconds())
}

func (p *LifecycleProgress) clear() {
	if p.visible {
		fmt.Print("\r\x1b[2K")
	}
}

func (p *LifecycleProgress) bar() string {
	width := adaptiveBarWidth()

	filled := 0
	if p.total > 0 {
		filled = p.done * width / p.total
	}

	filled = max(0, min(width, filled))

	return paint(green, strings.Repeat("█", filled)) +
		paint(dim, strings.Repeat("░", width-filled))
}

func (p *LifecycleProgress) complete(text string) {
	p.clear()

	if p.done < p.total {
		p.done++
	}

	success(text)
}

func (p *LifecycleProgress) wait(
	text string,
	timeout time.Duration,
	check func() bool,
) error {
	deadline := time.Now().Add(timeout)

	if !p.visible {
		fmt.Println("  Waiting: " + text)
	}

	for {
		if err := lifecycleContext.Err(); err != nil {
			p.clear()
			return err
		}

		if check() {
			if err := lifecycleContext.Err(); err != nil {
				p.clear()
				return err
			}
			p.complete(text)
			return nil
		}

		if !time.Now().Before(deadline) {
			p.clear()

			return fmt.Errorf(
				"%s timed out after %s",
				text, timeout,
			)
		}

		if p.visible {
			p.clear()

			spinner := spinnerFrames[p.frame%len(spinnerFrames)]

			line := fmt.Sprintf(
				"  %s %s [%s] %d/%d · %s",
				spinner,
				text,
				strings.Repeat("=", adaptiveBarWidth()),
				p.done,
				p.total,
				p.elapsed(),
			)

			if len([]rune(line)) >= terminalWidth() {
				fmt.Printf(
					"  %s %d/%d · %s",
					paint(cyan, spinner),
					p.done,
					p.total,
					p.elapsed(),
				)
			} else {
				fmt.Printf(
					"  %s %s [%s] %d/%d · %s",
					paint(cyan, spinner),
					text,
					p.bar(),
					p.done,
					p.total,
					p.elapsed(),
				)
			}

			p.frame++
		}

		select {
		case <-lifecycleContext.Done():
			p.clear()
			return lifecycleContext.Err()
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func (p *LifecycleProgress) finish(text string) {
	p.clear()

	fmt.Println()
	field("Progress", p.bar()+
		fmt.Sprintf(" %d/%d", p.done, p.total))
	field("Elapsed", p.elapsed())

	fmt.Println()
	success(text)
}
