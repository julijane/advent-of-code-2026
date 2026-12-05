package main

import (
	"strings"

	"github.com/julijane/advent-of-code-2026/aoc"
)

type timeMap map[int][]*button

func (t timeMap) save(target int, inst []*button) bool {
	if _, ok := t[target]; ok {
		return false
	}

	t[target] = inst
	return true
}

// func (t timeMap) print() {
// 	tk := slices.Collect(maps.Keys(t))
// 	slices.Sort(tk)
// 	for _, k := range tk {
// 		fmt.Printf("%-4d -> %s\n", k, t[k])
// 	}
// }

func parseInput(fileName string) []*button {
	line := aoc.NewInputFromFile(fileName).Lines()[0].Text
	buttonText := strings.Split(line, " ")

	buttons := []*button{}
	for _, inst := range buttonText {
		buttons = append(buttons, newButton(inst))
	}

	return buttons
}

func calc(fileName string) {
	part1 := 0
	part2 := 0

	buttons := parseInput(fileName)

	times := make(timeMap)
	times[0] = []*button{}

	numButtons := 1
	for {
		foundNew := false

		for priorTime, priorButtons := range times {
			if len(priorButtons) != numButtons-1 {
				continue
			}

			for _, button := range buttons {
				newTime := button.exec(priorTime)
				newButtons := append(priorButtons, button)

				if times.save(newTime, newButtons) {
					foundNew = true
				}
			}
		}

		if foundNew && numButtons == 3 {
			for k := range times {
				part1 += k
			}
		}

		if !foundNew {
			break
		}

		numButtons++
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
