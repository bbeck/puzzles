package main

import (
	"fmt"
	"math/cmplx"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var instructions = InputToInstructions()
	var solutions = Solve(instructions)
	var solution = solutions["X"]
	fmt.Printf("%d,%d\n", int(real(solution)), int(imag(solution)))
}

func Solve(instructions []Instruction) map[string]complex128 {
	type Row map[string]complex128
	const Epsilon = 1e-8

	// Each instruction can be turned into equations:
	//   A is at x,y       => A = x,y
	//   A is dx,dy from B => A - B = dx,dy
	//   A is between B, C => 2*A - B - C = 0
	toRow := func(i Instruction) Row {
		switch i.Kind {
		case "absolute":
			return Row{i.Target: 1, "=": complex(float64(i.Absolute.X), float64(i.Absolute.Y))}
		case "relative":
			return Row{i.Target: 1, i.Parents[0]: -1, "=": complex(float64(i.RelativeDX), float64(i.RelativeDY))}
		case "between":
			return Row{i.Target: 2, i.Parents[0]: -1, i.Parents[1]: -1, "=": 0}
		}
		panic("unreachable")
	}

	eliminate := func(row Row, pivot string, pivotRow Row) {
		if cmplx.Abs(row[pivot]) > Epsilon {
			coeff := row[pivot]
			for k, v := range pivotRow {
				row[k] -= coeff * v
				if cmplx.Abs(row[k]) <= Epsilon {
					delete(row, k)
				}
			}
		}
	}

	choosePivot := func(row Row) string {
		for k, v := range row {
			if k != "=" && cmplx.Abs(v) > Epsilon {
				return k
			}
		}
		panic("unreachable")
	}

	// As we encounter rows we'll keep track of pivot rows and use them to
	// eliminate the pivots from new rows.
	var pivots = make(map[string]Row)
	for _, instruction := range instructions {
		row := toRow(instruction)

		// Eliminate our existing pivots from this row.
		for pivot, pivotRow := range pivots {
			eliminate(row, pivot, pivotRow)
		}

		// Choose a pivot for this row and then eliminate it from all existing
		// pivots.
		pivot := choosePivot(row)
		coeff := row[pivot]
		for k := range row {
			row[k] /= coeff
		}
		for _, pivotRow := range pivots {
			eliminate(pivotRow, pivot, row)
		}

		// Save this row as a pivot row for the future
		pivots[pivot] = row
	}

	var solutions = make(map[string]complex128)
	for pivot, pivotRow := range pivots {
		if len(pivotRow) == 2 {
			solutions[pivot] = pivotRow["="]
		}
	}
	return solutions
}

type Instruction struct {
	Kind                   string // absolute, relative, between
	Target                 string
	Absolute               Point2D
	Parents                []string
	RelativeDX, RelativeDY int
}

func InputToInstructions() []Instruction {
	in.Replace(",", " ")

	return in.LinesTo(func(line string) Instruction {
		if strings.Contains(line, "is at") {
			var target string
			var x, y int
			fmt.Sscanf(line, "%s is at %d %d", &target, &x, &y)
			return Instruction{Kind: "absolute", Target: target, Absolute: Point2D{X: x, Y: y}}
		}

		if strings.Contains(line, "from") {
			var dx, dy int
			var target, parent string
			fmt.Sscanf(line, "%s is %d %d from %s", &target, &dx, &dy, &parent)
			return Instruction{Kind: "relative", Target: target, Parents: []string{parent}, RelativeDX: dx, RelativeDY: dy}
		}

		if strings.Contains(line, "between") {
			var target, parent1, parent2 string
			fmt.Sscanf(line, "%s is between %s and %s", &target, &parent1, &parent2)
			return Instruction{Kind: "between", Target: target, Parents: []string{parent1, parent2}}
		}

		panic("unreachable")
	})
}
