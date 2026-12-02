package main

import (
	"fmt"
	"strings"

	"github.com/bbeck/puzzles/lib/in"
)

const colors = "roygbv"

func main() {
	program := in.String()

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
