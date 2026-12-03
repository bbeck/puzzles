package main

import (
	"fmt"

	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var grid = in.ToStringGrid2D()
	var N = grid.Width

	var count int
	for s := 1; s <= N; s++ {
		for x := 0; x < N-s; x++ {
			for y := 0; y < N-s; y++ {
				if grid.Get(x, y) == "#" &&
					grid.Get(x+s, y) == "#" &&
					grid.Get(x, y+s) == "#" &&
					grid.Get(x+s, y+s) == "#" {
					count++
				}
			}
		}
	}
	fmt.Println(count)
}
