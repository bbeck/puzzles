package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var graph = InputToGraph()

	var corners []string
	for id, children := range graph {
		if len(children) == 2 {
			corners = append(corners, id)
		}
	}

	var distances = make(map[string]Set[int])
	for _, corner := range corners {
		ds, _ := Dijkstra(
			corner,
			func(node string) []string { return graph[node] },
			func(from, to string) int { return 1 },
		)
		for id, distance := range ds {
			distances[id] = distances[id].UnionElems(distance)
		}
	}

	for id := range distances {
		if len(distances[id]) == 1 {
			fmt.Println(id)
			break
		}
	}
}

func InputToGraph() map[string][]string {
	in.Replace("-", " ")
	in.Replace(",", " ")

	var graph = make(map[string][]string)
	in.LinesToS(func(in in.Scanner[any]) any {
		fields := in.Fields()
		for i := 1; i < len(fields); i++ {
			graph[fields[0]] = append(graph[fields[0]], fields[i])
			graph[fields[i]] = append(graph[fields[i]], fields[0])
		}
		return nil
	})
	return graph
}
