package main

import (
	"fmt"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var line = strings.ReplaceAll(string(in.Bytes()), "\n", "")
	fmt.Println(Minimum(line))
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
