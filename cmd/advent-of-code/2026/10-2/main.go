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
	var robots, shelters Set[Point2D]
	grid.ForEachPoint(func(p Point2D, s string) {
		if s == "@" {
			robots.Add(p)
		}
		if s == "S" {
			shelters.Add(p)
		}
	})

	var children = func(robots []Point2D) [][]Point2D {
		var children [][]Point2D
		for _, h := range []Heading{Up, Right, Down, Left} {
			var current []Point2D
			for _, robot := range robots {
				if next := robot.Move(h); grid.InBoundsPoint(next) && grid.GetPoint(next) != "#" {
					current = append(current, next)
				} else {
					current = append(current, robot)
				}
			}
			children = append(children, current)
		}
		return children
	}

	var goal = func(robots []Point2D) bool {
		for _, robot := range robots {
			if !shelters.Contains(robot) {
				return false
			}
		}
		return true
	}

	var id = func(robots []Point2D) [12]int { // at most 12 robots
		var id [12]int
		for i, robot := range robots {
			id[i] = robot.Y*grid.Width + robot.X
		}
		return id
	}

	var cost = func(from, to []Point2D) int {
		return 1
	}

	var distances = DistanceToNearestShelter(grid, shelters)
	var heuristic = func(robots []Point2D) int {
		var largest int
		for _, robot := range robots {
			largest = Max(largest, distances[robot])
		}
		return largest
	}

	var steps, _, _ = AStarSearchWithIdentity(
		robots.Entries(),
		children, goal, cost, heuristic, id,
	)
	return len(steps) - 1
}

func DistanceToNearestShelter(grid Grid2D[string], shelters Set[Point2D]) map[Point2D]int {
	// Run Dijkstra's algorithm from each shelter to build a map of how far away
	// from a shelter a given point is.
	var children = func(p Point2D) []Point2D {
		var children []Point2D
		grid.ForEachOrthogonalNeighborPoint(p, func(q Point2D, s string) {
			if s != "#" {
				children = append(children, q)
			}
		})
		return children
	}

	var cost = func(from, to Point2D) int {
		return 1
	}

	var distances = make(map[Point2D]int)
	for shelter := range shelters {
		var costs, _ = Dijkstra(shelter, children, cost)
		for p, costToShelter := range costs {
			var choices = []int{costToShelter}
			if oldCostToShelter, ok := distances[p]; ok {
				choices = append(choices, oldCostToShelter)
			}
			distances[p] = Min(choices...)
		}
	}
	return distances
}

func InputToGrids() []Grid2D[string] {
	var grids []Grid2D[string]
	for in.HasNext() {
		chunk := in.ChunkS[string]()
		grids = append(grids, chunk.StringGrid2D())
	}
	return grids
}
