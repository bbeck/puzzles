package main

import (
	"fmt"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var instructions = InputToInstructions()
	p := Resolve(instructions, "SHOVEL")
	fmt.Printf("%d,%d\n", p.X, p.Y)
}

func Resolve(instructions map[string]Instruction, node string) Point2D {
	switch instruction := instructions[node]; instruction.Kind {
	case "absolute":
		return instruction.Absolute

	case "relative":
		other := Resolve(instructions, instruction.Parents[0])
		return Point2D{X: other.X + instruction.RelativeDX, Y: other.Y + instruction.RelativeDY}

	case "between":
		other1, other2 := Resolve(instructions, instruction.Parents[0]), Resolve(instructions, instruction.Parents[1])
		return Point2D{X: (other1.X + other2.X) / 2, Y: (other1.Y + other2.Y) / 2}

	default:
		panic("not reachable")
	}
}

type Instruction struct {
	Kind                   string // absolute, relative, between
	Absolute               Point2D
	Parents                []string
	RelativeDX, RelativeDY int
}

func InputToInstructions() map[string]Instruction {
	in.Replace(",", " ")

	var instructions = make(map[string]Instruction)
	for in.HasNext() {
		var line = in.Line()

		if strings.Contains(line, "is at") {
			var node string
			var x, y int
			fmt.Sscanf(line, "%s is at %d %d", &node, &x, &y)
			instructions[node] = Instruction{Kind: "absolute", Absolute: Point2D{X: x, Y: y}}
		}

		if strings.Contains(line, "from") {
			var dx, dy int
			var node, parent string
			fmt.Sscanf(line, "%s is %d %d from %s", &node, &dx, &dy, &parent)
			instructions[node] = Instruction{Kind: "relative", Parents: []string{parent}, RelativeDX: dx, RelativeDY: dy}
		}

		if strings.Contains(line, "between") {
			var node, parent1, parent2 string
			fmt.Sscanf(line, "%s is between %s and %s", &node, &parent1, &parent2)
			instructions[node] = Instruction{Kind: "between", Parents: []string{parent1, parent2}}
		}
	}
	return instructions
}
