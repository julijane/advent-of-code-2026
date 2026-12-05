package main

import (
	"github.com/julijane/advent-of-code-2026/aoc"
)

func checkSeqLen(line []byte, seqLen int) bool {
	for n := range seqLen {
		expected := line[n]

		for nextPos := n + seqLen; nextPos < len(line); nextPos += seqLen {
			if expected == '?' {
				expected = line[nextPos]
				continue
			}

			if line[nextPos] != expected && line[nextPos] != '?' {
				return false
			}
		}
	}

	return true
}

func resultForLine(line []byte) int {
	for seqLen := 1; seqLen < len(line); seqLen++ {
		if checkSeqLen(line, seqLen) {
			return seqLen
		}
	}

	return len(line)
}

func calc(fileName string) {
	part1 := 0
	part2 := 0

	long := []byte{}
	for _, lineObj := range aoc.NewInputFromFile(fileName).Lines() {
		line := []byte(lineObj.Text)

		part1 += resultForLine(line)

		long = append(long, line...)
	}

	part2 = resultForLine(long)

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
