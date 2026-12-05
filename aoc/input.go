package aoc

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

type Input []byte

func (i Input) Lines() []Line {
	lines := []Line{}

	scanner := bufio.NewScanner(bytes.NewReader(i))

	lineNo := 0
	for ; scanner.Scan(); lineNo++ {
		lines = append(lines, Line{
			LineNo: lineNo,
			Text:   scanner.Text(),
		})
	}

	return lines
}

func (i Input) Objects(re string) Objects {
	var objects Objects

	for _, l := range i.Lines() {
		objects = append(objects, l.FindObjects(re)...)
	}

	return objects
}

func (i Input) Numbers() []int {
	return ExtractNumbers(string(i))
}

func (i Input) Grid() *Grid {
	l := i.Lines()
	grid := &Grid{
		Width:  len(l[0].Text),
		Height: len(l),
	}

	for _, line := range l {
		grid.Data = append(grid.Data, []byte(line.Text))
	}

	return grid
}

func NewInputFromFile(fileName string) Input {
	inputFile, err := os.Open(fileName)
	PanicOn(err, "opening %q", fileName)

	input, err := io.ReadAll(inputFile)
	PanicOn(err, "reading %q", fileName)

	return input
}
