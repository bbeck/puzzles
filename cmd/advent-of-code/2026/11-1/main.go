package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var instructions = InputToInstructions()

	var acc = 2026
	value := func(s string) int {
		if s == "acc" {
			return acc
		}
		return ParseInt(s)
	}

	for _, i := range instructions {
		if i.Kind == "conditional" && value(i.x) > value(i.y) {
			continue
		}

		switch i.op {
		case "+":
			acc = value(i.a) + value(i.b)
		case "-":
			acc = value(i.a) - value(i.b)
		}
	}
	fmt.Println(acc)
}

type Instruction struct {
	Kind     string // normal, conditional
	a, op, b string
	x, y     string // always less than
}

func InputToInstructions() []Instruction {
	return in.LinesToS(func(in in.Scanner[Instruction]) Instruction {
		var fields = in.Fields()
		var a, op, b = fields[2], fields[3], fields[4]

		if len(fields) == 5 {
			return Instruction{Kind: "normal", a: a, op: op, b: b}
		}

		var x, y = fields[6], fields[8]
		if fields[7] == ">" {
			x, y = y, x
		}
		return Instruction{Kind: "conditional", a: a, op: op, b: b, x: x, y: y}
	})
}
