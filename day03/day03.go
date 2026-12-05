package main

import (
	"slices"

	"github.com/julijane/advent-of-code-2026/aoc"
)

func calc(fileName string) {
	part1 := 0
	part2 := 0

	g := aoc.NewInputFromFile(fileName).Grid()
	points := g.FindAll('#')

	for idx, point1 := range points {
		for _, point2 := range points[idx+1:] {
			if point2.X <= point1.X {
				continue
			}

			dist := point2.Subtract(point1)

			if !slices.Contains(points, aoc.Coordinate{
				X: point1.X - dist.Y,
				Y: point1.Y + dist.X,
			}) {
				continue
			}

			if !slices.Contains(points, aoc.Coordinate{
				X: point2.X - dist.Y,
				Y: point2.Y + dist.X,
			}) {
				continue
			}

			part2++
			if point1.Y == point2.Y {
				part1++
			}

		}
	}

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
	calc("sample5.txt")
	calc("sample6.txt")
	calc("input.txt")
}
