package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/julijane/advent-of-code-2026/aoc"
)

func parseInput(fileName string) []string {
	line := aoc.NewInputFromFile(fileName).Lines()[0].Text
	buttons := strings.Split(line, " ")
	for idx, button := range buttons {
		buttons[idx] = strings.Trim(button, "[]")
	}

	return buttons
}

func pressButton(oldValue int, button string) int {
	if button == "bksp" {
		return oldValue / 10
	}

	if button[0] == '/' {
		return oldValue / aoc.Atoi(button[1:])
	}

	if len(button) > 1 && button[1] == '-' {
		s := strconv.Itoa(oldValue)
		s = strings.ReplaceAll(s, string(button[0]), string(button[3]))
		return aoc.Atoi(s)
	}

	var newValue int

	if button[0] == '*' {
		newValue = oldValue * aoc.Atoi(button[1:])
	} else if button == "oct" {
		newValue = aoc.Atoi(fmt.Sprintf("%o", oldValue))
	} else {
		newValue = oldValue*10 + aoc.Atoi(button)
	}

	if newValue >= 10000 {
		return oldValue
	}

	return newValue
}

func calc(fileName string) {
	part1 := 0
	part2 := 0

	buttons := parseInput(fileName)

	times := make(map[int]int)
	times[0] = 0

	foundNew := true
	for newNumButtons := 1; foundNew; newNumButtons++ {
		foundNew = false

		for oldTime, oldNumButtons := range times {
			if oldNumButtons != newNumButtons-1 {
				continue
			}

			for _, button := range buttons {
				newTime := pressButton(oldTime, button)
				if _, ok := times[newTime]; ok {
					continue
				}

				times[newTime] = newNumButtons
				foundNew = true
			}
		}

		if foundNew && newNumButtons == 3 {
			for k := range times {
				part1 += k
			}
		}
	}

	for k := range times {
		part2 += k
	}

	aoc.Result(
		fileName,
		part1,
		part2,
	)
}

func main() {
	calc("sample1.txt")
	calc("input.txt")
}
