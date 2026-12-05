package main

import (
	"cmp"

	"github.com/julijane/advent-of-code-2026/aoc"
)

func calc(fileName string) {
	valueCount := make(aoc.Map[int, int])
	for _, num := range aoc.NewInputFromFile(fileName).Numbers() {
		valueCount[num]++
	}

	values := valueCount.KeysSorted(func(_, _, aVal, bVal int) int {
		return cmp.Compare(bVal, aVal)
	})

	maxIdx := len(values) - 1

	aoc.Result(
		fileName,
		values[0]*values[1]*values[2],
		values[maxIdx]*values[maxIdx-1]*values[maxIdx-2],
	)
}

func main() {
	calc("sample1.txt")
	calc("input.txt")
}
