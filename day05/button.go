package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/julijane/advent-of-code-2026/aoc"
)

const (
	op_append = iota
	op_mul    = iota
	op_div    = iota
	op_mod    = iota
	op_oct    = iota
	op_bksp   = iota
)

type button struct {
	op         int
	valA, valB int
}

// func (b *button) String() string {
// 	switch b.op {
// 	case op_append:
// 		return fmt.Sprintf("[%d]", b.valA)
// 	case op_mul:
// 		return fmt.Sprintf("[*%d]", b.valA)
// 	case op_div:
// 		return fmt.Sprintf("[/%d]", b.valA)
// 	case op_mod:
// 		return fmt.Sprintf("[%d->%d]", b.valA, b.valB)
// 	case op_oct:
// 		return "[oct]"
// 	case op_bksp:
// 		return "[bksp]"
// 	default:
// 		return "[???]"
// 	}
// }

func newButton(desc string) *button {
	desc = strings.TrimPrefix(desc, "[")
	desc = strings.TrimSuffix(desc, "]")

	if desc == "bksp" {
		return &button{
			op: op_bksp,
		}
	}

	if desc == "oct" {
		return &button{
			op: op_oct,
		}
	}

	if desc[0] == '*' {
		return &button{
			op:   op_mul,
			valA: aoc.Atoi(desc[1:]),
		}
	}

	if desc[0] == '/' {
		return &button{
			op:   op_div,
			valA: aoc.Atoi(desc[1:]),
		}
	}

	if len(desc) > 1 && desc[1] == '-' {
		return &button{
			op:   op_mod,
			valA: aoc.Atoi(desc[0:1]),
			valB: aoc.Atoi(desc[3:4]),
		}
	}

	return &button{
		op:   op_append,
		valA: aoc.Atoi(desc),
	}
}

func returnValue(old, new int) int {
	if new >= 10000 {
		return old
	}
	return new
}

func (b *button) exec(oldValue int) int {
	if b.op == op_append {
		return returnValue(oldValue, oldValue*10+b.valA)
	}

	if b.op == op_mul {
		return returnValue(oldValue, oldValue*b.valA)
	}

	if b.op == op_div {
		return oldValue / b.valA
	}

	if b.op == op_bksp {
		return oldValue / 10
	}

	if b.op == op_mod {
		s := strconv.Itoa(oldValue)
		s = strings.ReplaceAll(s, fmt.Sprintf("%d", b.valA), fmt.Sprintf("%d", b.valB))
		return aoc.Atoi(s)
	}

	if b.op == op_oct {
		return returnValue(oldValue, aoc.Atoi(fmt.Sprintf("%o", oldValue)))
	}

	panic("invalid button")
}
