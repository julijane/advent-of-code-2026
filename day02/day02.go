package main

import (
	"github.com/julijane/advent-of-code-2026/aoc"
)

type Pattern map[byte]byte

func (p Pattern) dist(a, b byte) int {
	from := int(p[a])
	to := int(p[b])
	l := len(p)

	if d := (to - from + l) % l; d != 0 {
		return d
	}
	return l
}

func newPattern(patternString string) Pattern {
	index := make(map[byte]byte)

	for x := range len(patternString) {
		index[patternString[x]] = byte(x)
	}

	return Pattern(index)
}

func calc(fileName string) {
	program := []byte(aoc.NewInputFromFile(fileName).Lines()[0].Text)

	pattern := newPattern("oygbvr")

	part1 := 0
	curPos := byte('r')
	for _, nextPos := range program {
		part1 += pattern.dist(curPos, nextPos)
		curPos = nextPos
	}

	part2 := 0
	byteCount := make(aoc.Map[byte, int])
	for _, b := range program {
		byteCount[b]++
	}

	d := 0
	for b := range pattern {
		if _, ok := byteCount[b]; ok {
			d++
		}
	}
	if d == len(pattern) {
		d--
	}

	part2 = len(program)*6 - d

	aoc.Result(
		fileName,
		part1,
		part2,
	)
}

func main() {
	calc("sample1.txt")
	calc("sample2.txt")
	calc("sample3.txt")
	calc("sample4.txt")
	calc("input.txt")
}
