package main

import (
	"fmt"
	"strings"
)

func editDistance(a, b string) int {
	x := []rune(a)
	y := []rune(b)

	n, m := len(x), len(y)
	maximum := n + m

	d := make([][]int, n+2)

	for i := range d {
		d[i] = make([]int, m+2)
	}

	d[0][0] = maximum

	for i := 0; i <= n; i++ {
		d[i+1][0] = maximum
		d[i+1][1] = i
	}

	for j := 0; j <= m; j++ {
		d[0][j+1] = maximum
		d[1][j+1] = j
	}

	last := make(map[rune]int)

	for i := 1; i <= n; i++ {
		matched := 0

		for j := 1; j <= m; j++ {
			i1 := last[y[j-1]]
			j1 := matched

			cost := 1

			if x[i-1] == y[j-1] {
				cost = 0
				matched = j
			}

			d[i+1][j+1] = min(
				d[i][j]+cost,
				d[i+1][j]+1,
				d[i][j+1]+1,
				d[i1][j1]+(i-i1-1)+1+(j-j1-1),
			)
		}

		last[x[i-1]] = i
	}

	return d[n+1][m+1]
}

func suggestCommand(input string, commands []string) string {
	best := ""
	distance := 3
	tied := false

	for _, command := range commands {
		score := editDistance(
			strings.ToLower(input),
			command,
		)

		if score < distance {
			best = command
			distance = score
			tied = false
		} else if score == distance {
			tied = true
		}
	}

	if tied {
		return ""
	}

	return best
}

func unknownCommand(
	input string,
	scope string,
	commands []string,
) error {
	if suggestion := suggestCommand(input, commands); suggestion != "" {
		return fmt.Errorf(
			"unknown command %q\nDid you mean %q?",
			input,
			scope+" "+suggestion,
		)
	}

	return fmt.Errorf(
		"unknown command %q\nUse %s help",
		input,
		scope,
	)
}

var mainCommands = []string{
	"start", "stop", "exit", "restart",
	"login", "exec", "status", "stats",
	"ports", "doctor", "info", "logs", "version",
	"help", "completion",
}

var portCommands = []string{
	"list", "status", "add", "remove",
	"reload", "help",
}
