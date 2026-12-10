package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var grids = InputToGrids()

	var product = 1
	for _, grid := range grids {
		product *= Solve(grid)
	}
	fmt.Println(product)
}

func Solve(grid Grid2D[string]) int {
	var robots []Point2D
	grid.ForEachPoint(func(p Point2D, s string) {
		if s == "@" {
			robots = append(robots, p)
		}
	})

	var children = func(p Point2D) []Point2D {
		var children []Point2D
		grid.ForEachOrthogonalNeighborPoint(p, func(q Point2D, s string) {
			if s != "#" {
				children = append(children, q)
			}
		})
		return children
	}

	var goal = func(p Point2D) bool {
		return grid.GetPoint(p) == "S"
	}

	var sum int
	for _, robot := range robots {
		steps, _ := BreadthFirstSearch(robot, children, goal)
		sum += len(steps) - 1
	}

	return sum
}

func InputToGrids() []Grid2D[string] {
	var grids []Grid2D[string]
	for in.HasNext() {
		chunk := in.ChunkS[string]()
		grids = append(grids, chunk.StringGrid2D())
	}
	return grids
}
