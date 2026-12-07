package main

import (
	"fmt"
	"math"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var graph = InputToGraph()
	var N = int(math.Sqrt(float64(len(graph))))

	var corners []string
	for id, children := range graph {
		if len(children) == 2 {
			corners = append(corners, id)
		}
	}

	// Determine the distance of each node to the corners.
	var distances = make(map[string][]int)
	for _, corner := range corners {
		var ds, _ = Dijkstra(
			corner,
			func(node string) []string { return graph[node] },
			func(from, to string) int { return 1 },
		)
		for id, distance := range ds {
			distances[id] = append(distances[id], distance)
		}
	}

	// Choose two adjacent corners.  We'll arbitrarily choose the first corner,
	// but will need to identify another corner that adjacent to it and not
	// diagonal.
	var c0, idx0, idx1 = corners[0], 0, -1
	for idx, c := range corners[1:] {
		if distances[c][1] == Min(distances[c0][1:]...) {
			idx1 = idx
		}
	}

	// For every other point let d0 and d1 be the distance to c0 and c1.  Since c0
	// is at the origin we know that d0 = x+y.  Given c1 is the bottom right
	// corner we know that d1 = (N-1)-x + y.  Solving gives us
	//   x = [d0 - d1 + (N-1)]/2
	//   y = d0 - x
	var coordinates = make(map[string]Point2D)
	for id := range graph {
		var d0, d1 = distances[id][idx0], distances[id][idx1]
		var x = (d0 - d1 + N - 1) / 2
		var y = d0 - x
		coordinates[id] = Point2D{X: x, Y: y}
	}

	// When we arbitrarily placed c0 and c1 we likely got it incorrect by a flip
	// or rotation.  Use the known point locations to correct our coordinates.
	var expected = map[string]Point2D{
		"1": {X: 47, Y: 30},
		"2": {X: 29, Y: 59},
		"3": {X: 56, Y: 35},
	}

	// First, we may need to transpose our coordinates.  We put c0 and c1 next to
	// each other horizontally, but in reality they need to be next to each other
	// vertically.
	if Abs(coordinates["1"].X-coordinates["2"].X) != Abs(expected["1"].X-expected["2"].X) {
		for id, p := range coordinates {
			coordinates[id] = Point2D{X: p.Y, Y: p.X}
		}
	}

	// Next, we put c0 to the left of c1 but in reality they could be flipped.
	if coordinates["1"].X-coordinates["2"].X != expected["1"].X-expected["2"].X {
		for id, p := range coordinates {
			coordinates[id] = Point2D{X: -p.X, Y: p.Y}
		}
	}
	if coordinates["1"].Y-coordinates["2"].Y != expected["1"].Y-expected["2"].Y {
		for id, p := range coordinates {
			coordinates[id] = Point2D{X: p.X, Y: -p.Y}
		}
	}

	// Lastly, we placed c0 at (0, 0) but it may not actually be there so we have
	// to translate the coordinates.
	var dx, dy = expected["1"].X - coordinates["1"].X, expected["1"].Y - coordinates["1"].Y
	for id, p := range coordinates {
		coordinates[id] = Point2D{X: p.X + dx, Y: p.Y + dy}
	}

	fmt.Printf("%d,%d\n", coordinates["2026"].X, coordinates["2026"].Y)
}

func InputToGraph() map[string][]string {
	in.Replace("-", " ")
	in.Replace(",", " ")

	var graph = make(map[string][]string)
	in.LinesToS(func(in in.Scanner[any]) any {
		var fields = in.Fields()
		for i := 1; i < len(fields); i++ {
			graph[fields[0]] = append(graph[fields[0]], fields[i])
			graph[fields[i]] = append(graph[fields[i]], fields[0])
		}
		return nil
	})
	return graph
}
