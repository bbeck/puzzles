package main

import (
	"fmt"
	"strings"

	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	// Build the haystack out of the letters without spaces.  Simultaneously
	// build a mapping of character position in the haystack to the index of the
	// word it is in.
	var sb strings.Builder
	var indices []int
	var index int
	for _, ch := range in.Line() {
		if ch == ' ' {
			index++
			continue
		}

		sb.WriteRune(ch)
		indices = append(indices, index)
	}

	var haystack = sb.String()
	var needles = in.Lines()

	var sum int
	for _, needle := range needles {
		idx := strings.Index(haystack, needle)
		if idx == -1 {
			sum += -1
			continue
		}
		sum += indices[idx]
	}
	fmt.Println(sum)
}
