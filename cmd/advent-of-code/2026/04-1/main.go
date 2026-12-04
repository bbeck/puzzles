package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var sum int
	for _, line := range in.Lines() {
		sum += Minimum(line)
	}
	fmt.Println(sum)
}

func Minimum(s string) int {
outer:
	for n := 1; n <= len(s); n++ {
		var candidates = make([]Set[rune], n)
		for i, ch := range s {
			if ch != '?' {
				candidates[i%n].Add(ch)
			}
			if len(candidates[i%n]) > 1 {
				continue outer
			}
		}

		return n
	}

	panic("unreachable")
}
