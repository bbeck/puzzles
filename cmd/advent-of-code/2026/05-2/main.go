package main

import (
	"fmt"
	"strconv"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	buttons := InputToButtons()

	var children = func(value int) []int {
		var children Set[int]
		for _, button := range buttons {
			var child = button.Eval(value)
			if child < 10000 {
				children.Add(child)
			}
		}
		return children.Entries()
	}

	var seen Set[int]
	var goal = func(value int) bool {
		seen.Add(value)
		return false
	}

	BreadthFirstSearch(0, children, goal)
	fmt.Println(Sum(seen.Entries()...))
}

type Button struct {
	Kind     string
	Number   int
	From, To string
}

func (b Button) Eval(value int) int {
	switch b.Kind {
	case "number":
		return 10*value + b.Number

	case "multiply":
		return value * b.Number

	case "divide":
		return value / b.Number

	case "replace":
		return ParseInt(strings.ReplaceAll(strconv.Itoa(value), b.From, b.To))

	case "octal":
		return ParseInt(strconv.FormatInt(int64(value), 8))

	case "backspace":
		return value / 10
	}

	panic("unreachable")
}

func InputToButtons() []Button {
	in.Remove("[", "]")

	var buttons []Button
	for _, field := range in.Fields() {
		switch {
		case strings.HasPrefix(field, "*"):
			buttons = append(buttons, Button{Kind: "multiply", Number: ParseInt(field[1:])})

		case strings.HasPrefix(field, "/"):
			buttons = append(buttons, Button{Kind: "divide", Number: ParseInt(field[1:])})

		case strings.Contains(field, "->"):
			var from, to, _ = strings.Cut(field, "->")
			buttons = append(buttons, Button{Kind: "replace", From: from, To: to})

		case field == "oct":
			buttons = append(buttons, Button{Kind: "octal"})

		case field == "bksp":
			buttons = append(buttons, Button{Kind: "backspace"})

		default:
			buttons = append(buttons, Button{Kind: "number", Number: ParseInt(field)})
		}
	}
	return buttons
}
