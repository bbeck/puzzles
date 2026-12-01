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
	var n = len(entries)
	fmt.Println(entries[n-1].Value * entries[n-2].Value * entries[n-3].Value)
}
