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

	for idx, corner1 := range points {
		for _, corner2 := range points[idx+1:] {
			// only when corner 1 is top left and corner 2 is top right
			if corner2.X <= corner1.X {
				continue
			}

			dist := corner2.Subtract(corner1)

			// corner 3: bottom left; corner 4: bottom right
			if !slices.Contains(points, aoc.Coordinate{
				X: corner1.X - dist.Y,
				Y: corner1.Y + dist.X,
			}) || !slices.Contains(points, aoc.Coordinate{
				X: corner2.X - dist.Y,
				Y: corner2.Y + dist.X,
			}) {
				continue
			}

			part2++
			if corner1.Y == corner2.Y {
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
