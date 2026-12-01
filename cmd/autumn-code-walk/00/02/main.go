package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var vertices Set[string]
	var edges = make(map[string][]string)

	for in.HasNext() {
		lhs, rhs := in.Cut(" -- ")
		vertices.Add(lhs, rhs)
		edges[lhs] = append(edges[lhs], rhs)
		edges[rhs] = append(edges[rhs], lhs)
	}

	// Start a random location and find the furthest place away.  The furthest
	// place away must be one end of a longest chain.  Then turn it around and
	// find the node that's the furthest from the end of the chain.  That should
	// give us the length of the longest chain in the graph.
	var start = vertices.Entries()[0]
	u, _ := Furthest(start, edges)
	_, distance := Furthest(u, edges)
	fmt.Println(distance)
}

func Furthest(v string, edges map[string][]string) (string, int) {
	var distances = make(map[string]int)
	children := func(v string) []string {
		var children = edges[v]
		for _, child := range children {
			distances[child] = distances[v] + 1
		}
		return children
	}

	goal := func(v string) bool { return false }
	BreadthFirstSearch(v, children, goal)

	var furthest string
	var furthestDistance int
	for v, distance := range distances {
		if distance > furthestDistance {
			furthest = v
			furthestDistance = distance
		}
	}
	return furthest, furthestDistance
}
