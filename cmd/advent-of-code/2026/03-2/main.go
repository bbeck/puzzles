package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var grid = in.ToStringGrid2D()

	var ps []Point2D
	grid.ForEachPoint(func(p Point2D, s string) {
		if s == "#" {
			ps = append(ps, p)
		}
	})

	var count int
	var set = SetFrom(ps...)
	for i, tl := range ps {
		for _, tr := range ps[i+1:] {
			dx, dy := tr.X-tl.X, tr.Y-tl.Y
			if dx <= 0 {
				continue
			}

			var br = Point2D{X: tr.X - dy, Y: tr.Y + dx}
			var bl = Point2D{X: tl.X - dy, Y: tl.Y + dx}
			if set.Contains(br) && set.Contains(bl) {
				count++
			}
		}
	}
	fmt.Println(count)
}
