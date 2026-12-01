package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	grid := in.ToStringGrid2D()

	var start State
	var target Point2D
	grid = grid.MapPoint(func(p Point2D, s string) string {
		if s == "X" {
			start.Current = p
			return "."
		}
		if s == "*" {
			start.Boulder = p
			return "."
		}
		if s == "T" {
			target = p
			return "."
		}
		return s
	})

	var costs = make(map[State]map[State]int)
	children := func(prev State) []State {
		if _, ok := costs[prev]; !ok {
			costs[prev] = make(map[State]int)
		}

		// Compute the distance to each side of the boulder, keeping track of only
		// the sides that are reachable and can be pushed.
		var toVisit Set[Point2D]
		grid.ForEachOrthogonalNeighborPoint(prev.Boulder, func(p Point2D, s string) {
			if s == "#" {
				return
			}

			for _, h := range []Heading{Up, Right, Down, Left} {
				if p.Move(h) == prev.Boulder && grid.InBoundsPoint(prev.Boulder.Move(h)) && grid.GetPoint(prev.Boulder.Move(h)) != "#" {
					toVisit.Add(p)
				}
			}
		})

		// Compute the cost to reach each target node from the current one using a
		// BFS.  Terminate the BFS once there are no longer any nodes to visit.
		var costMap = map[Point2D]int{prev.Current: 0}
		toVisit.Remove(prev.Current)

		var queue = []Point2D{prev.Current}
		for len(queue) > 0 && len(toVisit) > 0 {
			var p Point2D
			p, queue = queue[0], queue[1:]

			grid.ForEachOrthogonalNeighborPoint(p, func(q Point2D, s string) {
				if _, seen := costMap[q]; seen || s == "#" || q == prev.Boulder {
					return
				}
				costMap[q] = costMap[p] + 1
				toVisit.Remove(q)
				queue = append(queue, q)
			})
		}

		var children []State

		// If we're standing next to the boulder, this is an opportunity to push it
		// directly away from us.  At most one of these can match.
		if prev.Current.Down() == prev.Boulder && grid.InBoundsPoint(prev.Boulder.Down()) && grid.GetPoint(prev.Boulder.Down()) != "#" {
			var next = State{Current: prev.Boulder, Boulder: prev.Boulder.Down()}
			children = append(children, next)
			costs[prev][next] = 1
		}
		if prev.Current.Up() == prev.Boulder && grid.InBoundsPoint(prev.Boulder.Up()) && grid.GetPoint(prev.Boulder.Up()) != "#" {
			var next = State{Current: prev.Boulder, Boulder: prev.Boulder.Up()}
			children = append(children, next)
			costs[prev][next] = 1
		}
		if prev.Current.Left() == prev.Boulder && grid.InBoundsPoint(prev.Boulder.Left()) && grid.GetPoint(prev.Boulder.Left()) != "#" {
			var next = State{Current: prev.Boulder, Boulder: prev.Boulder.Left()}
			children = append(children, next)
			costs[prev][next] = 1
		}
		if prev.Current.Right() == prev.Boulder && grid.InBoundsPoint(prev.Boulder.Right()) && grid.GetPoint(prev.Boulder.Right()) != "#" {
			var next = State{Current: prev.Boulder, Boulder: prev.Boulder.Right()}
			children = append(children, next)
			costs[prev][next] = 1
		}

		// We can also walk to any other side of the boulder that we can reach.
		for _, h := range []Heading{Up, Right, Down, Left} {
			var side = prev.Boulder.Move(h)
			if side == prev.Current {
				continue
			}

			if cost, ok := costMap[side]; ok {
				var next = State{Current: side, Boulder: prev.Boulder}
				children = append(children, next)
				costs[prev][next] = cost
			}
		}

		return children
	}

	goal := func(s State) bool {
		return s.Boulder == target
	}

	cost := func(from, to State) int {
		return costs[from][to]
	}

	heuristic := func(s State) int {
		return s.Boulder.ManhattanDistance(target)
	}

	_, distance, _ := AStarSearch(start, children, goal, cost, heuristic)
	fmt.Println(distance)
}

type State struct {
	Current, Boulder Point2D
}
