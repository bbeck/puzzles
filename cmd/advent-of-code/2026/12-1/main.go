package main

import (
	"fmt"
	"math"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	grids := InputToGrids()

	// Through some exploration of the level 1 grid it can be seen that all of
	// the entrances on each side is a dead end except for the center one.  This
	// means that we can view every cell at every level of the grid the same way,
	// as a cell with 4 entrances, one per side, and a distance to travel between
	// them.  Not all center doors are usable, so some of the distances may be
	// infinite.
	fmt.Println(Distances(grids, "T", 9)[Left][Right])
}

var memo = make(map[string][4][4]int)

func Distances(grids map[string][2]Grid2D[string], id string, level int) [4][4]int {
	var key = fmt.Sprintf("%s@%d", id, level)
	if v, ok := memo[key]; ok {
		return v
	}

	if level == 0 {
		v := MundaneDistances(grids[id][MUNDANE])
		memo[key] = v
		return v
	}

	v := RecursiveDistances(grids, grids[id][RECURSIVE], level)
	memo[key] = v
	return v
}

func MundaneDistances(grid Grid2D[string]) [4][4]int {
	var W, H = grid.Width, grid.Height
	var children = func(p Point2D) []Point2D {
		var children []Point2D
		grid.ForEachOrthogonalNeighborPoint(p, func(q Point2D, s string) {
			if s != "#" {
				children = append(children, q)
			}
		})
		return children
	}

	// The points we care about, the entrances/exits on the middles of each side.
	var ps = map[Heading]Point2D{
		Up:    {X: W / 2, Y: 0},
		Right: {X: W - 1, Y: H / 2},
		Down:  {X: W / 2, Y: H - 1},
		Left:  {X: 0, Y: H / 2},
	}
	var dist = [4][4]int{
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
	}
	for sside, start := range ps {
		d, _ := Dijkstra(start, children, func(from, to Point2D) int { return 1 })
		for eside, end := range ps {
			if _, ok := d[end]; ok {
				dist[sside][eside] = d[end]
			}
		}
	}

	return dist
}

func RecursiveDistances(grids map[string][2]Grid2D[string], grid Grid2D[string], level int) [4][4]int {
	var W, H = grid.Width, grid.Height

	type State struct {
		X, Y int
		Door Heading
	}
	var children = func(s State) []State {
		var children []State

		// We can move to a different exit of this cell if it's reachable
		dist := Distances(grids, grid.Get(s.X, s.Y), level-1)
		for _, h := range []Heading{Up, Right, Down, Left} {
			if h != s.Door && dist[s.Door][h] < math.MaxInt {
				children = append(children, State{X: s.X, Y: s.Y, Door: h})
			}
		}

		// We can move to the cell adjacent to the exit we're at
		if s.Door == Up && grid.InBounds(s.X, s.Y-1) {
			children = append(children, State{X: s.X, Y: s.Y - 1, Door: Down})
		}
		if s.Door == Right && grid.InBounds(s.X+1, s.Y) {
			children = append(children, State{X: s.X + 1, Y: s.Y, Door: Left})
		}
		if s.Door == Down && grid.InBounds(s.X, s.Y+1) {
			children = append(children, State{X: s.X, Y: s.Y + 1, Door: Up})
		}
		if s.Door == Left && grid.InBounds(s.X-1, s.Y) {
			children = append(children, State{X: s.X - 1, Y: s.Y, Door: Right})
		}

		return children
	}

	var cost = func(from, to State) int {
		// If from.X == to.X && from.Y == to.Y then we're moving within the same
		// cell and need to look up the distance from some distance matrix
		if from.X == to.X && from.Y == to.Y {
			dist := Distances(grids, grid.Get(from.X, from.Y), level-1)
			return dist[from.Door][to.Door]
		}

		// If from.X != to.X || from.Y != to.Y then we're moving to a new cell, the
		// cost of that is just 1 step.
		return 1
	}

	// The states we care about, the entrances/exits on the middles of each side.
	var ps = map[Heading]State{
		Up:    {X: W / 2, Y: 0, Door: Up},
		Right: {X: W - 1, Y: H / 2, Door: Right},
		Down:  {X: W / 2, Y: H - 1, Door: Down},
		Left:  {X: 0, Y: H / 2, Door: Left},
	}
	var dist = [4][4]int{
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
		{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt},
	}
	for sside, start := range ps {
		d, _ := Dijkstra(start, children, cost)
		for eside, end := range ps {
			if _, ok := d[end]; ok {
				dist[sside][eside] = d[end]
			}
		}
	}

	return dist
}

const (
	RECURSIVE = 0
	MUNDANE   = 1
)

func InputToGrids() map[string][2]Grid2D[string] {
	var grids = make(map[string][2]Grid2D[string])

	var chunk in.Scanner[string]
	for in.HasNext() {
		chunk = in.ChunkS[string]()

		var id string
		chunk.Scanf("Room \"%s\":", &id)

		var recursive Grid2D[string]
		chunk = in.ChunkS[string]()
		recursive = chunk.StringGrid2D()

		var mundane Grid2D[string]
		chunk = in.ChunkS[string]()
		mundane = chunk.StringGrid2D()

		grids[id] = [2]Grid2D[string]{RECURSIVE: recursive, MUNDANE: mundane}
	}

	return grids
}
