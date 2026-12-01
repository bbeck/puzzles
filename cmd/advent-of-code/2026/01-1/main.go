package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var fc FrequencyCounter[int]
	for in.HasNext() {
		fc.Add(in.Int())
	}

	var entries = fc.Entries()
	fmt.Println(entries[0].Value * entries[1].Value * entries[2].Value)
}
