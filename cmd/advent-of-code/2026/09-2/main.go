package main

import (
	"fmt"
	"math/bits"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var grid = in.ToStringGrid2D()

	var needed int
	var ds DisjointSet[Point2D]
	grid.ForEachPoint(func(p Point2D, s string) {
		if s == "#" {
			return
		}

		needed++
		ds.Add(p)
		for n := range neighbors(p, Masks[s]) {
			ds.UnionWithAdd(p, n)
		}
	})

	var link = func(p Point2D, mask direction) {
		grid.SetPoint(p, Pieces[mask])
		for n := range neighbors(p, mask) {
			ds.Union(p, n)
		}
	}

	for {
		var changed bool
		grid.ForEachPoint(func(p Point2D, s string) {
			if s != "." {
				return
			}

			// Compute yes/maybe masks for the current point.  The yes mask contains
			// directions we definitely have an edge to, while maybe contains
			// directions we might have an edge to.  We don't allow an edge to be a
			// maybe if it would join one segment to itself -- unless that segment
			// already contains all of the needed points and this last edge is closing
			// the loop.
			var segmentP, _ = ds.Find(p)
			var yes, maybe direction
			for q, dir := range neighbors(p, U|R|D|L) {
				if !grid.InBoundsPoint(q) {
					continue
				}

				var segmentQ, _ = ds.Find(q)
				if t := grid.GetPoint(q); Masks[t]&opposite(dir) > 0 {
					yes |= dir
				} else if t == "." && (segmentP != segmentQ || ds.Size(segmentP) == needed) {
					maybe |= dir
				}
			}

			if bits.OnesCount(yes) == 2 {
				link(p, yes)
				changed = true
			} else if bits.OnesCount(yes|maybe) == 2 {
				link(p, yes|maybe)
				changed = true
			}
		})

		if !changed {
			break
		}
	}

	var sum int
	grid.ForEach(func(x, y int, s string) {
		var position = y + 1000*x + 1
		sum += position * Scores[s]
	})
	fmt.Println(sum)
}

type direction = uint

const (
	U direction = 1
	R direction = 2
	D direction = 4
	L direction = 8
)

var Directions = []direction{U, R, D, L}

var Masks = map[string]direction{
	"|": U | D, "-": R | L,
	"F": D | R, "7": D | L,
	"L": U | R, "J": U | L,
}

var Pieces = map[direction]string{
	U | D: "|", R | L: "-",
	D | R: "F", D | L: "7",
	U | R: "L", U | L: "J",
}

var Scores = map[string]int{
	"|": 2, "-": 3,
	"F": 5, "7": 7,
	"L": 11, "J": 13,
}

func neighbors(p Point2D, mask direction) map[Point2D]direction {
	var headings = map[direction]Heading{U: Up, R: Right, D: Down, L: Left}

	var ns = make(map[Point2D]direction)
	for _, dir := range Directions {
		if mask&dir != 0 {
			ns[p.Move(headings[dir])] = dir
		}
	}
	return ns
}

func opposite(dir direction) direction {
	var opposites = map[direction]direction{U: D, R: L, D: U, L: R}
	return opposites[dir]
}
