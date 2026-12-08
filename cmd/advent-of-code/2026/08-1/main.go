package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var seed, start, length = InputToParameters()
	var bs = seed

	var current int
	for n := 1; len(bs) <= start+length; n++ {
		bs = append(bs, Reversed(bs[current:current+n])...)
		current++
	}
	fmt.Printf("%s\n", bs[start-1:start-1+length])
}

func InputToParameters() ([]byte, int, int) {
	var seed = in.Split(": ")[1]
	var start = ParseInt(in.Split(": ")[1])
	var length = ParseInt(in.Split(": ")[1])
	return []byte(seed), start, length
}
