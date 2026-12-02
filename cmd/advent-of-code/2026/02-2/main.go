package main

import (
	"fmt"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

const colors = "roygbv"

func main() {
	program := in.String()

	var counts FrequencyCounter[rune]
	for _, ch := range program {
		counts.Add(ch)
	}

	program = strings.Repeat("r", counts.GetCount('r')) +
		strings.Repeat("v", counts.GetCount('v')) +
		strings.Repeat("b", counts.GetCount('b')) +
		strings.Repeat("g", counts.GetCount('g')) +
		strings.Repeat("y", counts.GetCount('y')) +
		strings.Repeat("o", counts.GetCount('o'))

	var current, distance int
	for _, ch := range program {
		next := strings.IndexRune(colors, ch)
		distance += next - current
		if next <= current {
			distance += len(colors)
		}
		current = next
	}

	fmt.Println(distance)
}
