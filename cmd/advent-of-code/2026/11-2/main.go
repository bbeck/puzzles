package main

import (
	"cmp"
	"fmt"
	"slices"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var instructions = InputToInstructions()

	var accs = []Interval{{2026, 2026}}
	for _, instruction := range Reversed(instructions) {
		var next []Interval
		for _, acc := range accs {
			next = append(next, instruction.Undo(acc)...)
		}

		accs = Collapse(next)
	}

	var count int
	for _, interval := range accs {
		count += interval.End - interval.Start + 1
	}
	fmt.Println(count)
}

type Interval struct {
	Start, End int
}

func Collapse(intervals []Interval) []Interval {
	// Collapse adjacent intervals
	slices.SortFunc(intervals, func(a, b Interval) int {
		return cmp.Or(cmp.Compare(a.Start, b.Start), cmp.Compare(a.End, b.End))
	})

	var collapsed []Interval
	var current = intervals[0]
	for _, interval := range intervals[1:] {
		if interval.Start <= current.End+1 {
			current.End = Max(current.End, interval.End)
			continue
		}

		collapsed = append(collapsed, current)
		current = interval
	}
	return append(collapsed, current)
}

type Instruction struct {
	Kind     string // normal, conditional
	a, op, b string
	x, y     string // always less than
}

func (i Instruction) Undo(acc Interval) []Interval {
	var maybe Interval
	if i.a == "acc" && i.op == "+" {
		// acc(t+1) = acc(t) + b  =>  acc(t) = acc(t+1) - b
		maybe = Interval{Start: acc.Start - ParseInt(i.b), End: acc.End - ParseInt(i.b)}
	}
	if i.a == "acc" && i.op == "-" {
		// acc(t+1) = acc(t) - b  =>  acc(t) = acc(t+1) + b
		maybe = Interval{Start: acc.Start + ParseInt(i.b), End: acc.End + ParseInt(i.b)}
	}
	if i.a != "acc" && i.op == "+" {
		// acc(t+1) = a + acc(t)  =>  acc(t) = acc(t+1) - a
		maybe = Interval{Start: acc.Start - ParseInt(i.a), End: acc.End - ParseInt(i.a)}
	}
	if i.a != "acc" && i.op == "-" {
		// acc(t+1) = a - acc(t)  =>  acc(t) = a - acc(t+1)
		maybe = Interval{Start: ParseInt(i.a) - acc.End, End: ParseInt(i.a) - acc.Start}
	}

	if i.Kind == "normal" {
		return []Interval{maybe}
	}

	// When we have a condition we have to consider the case where it was met as
	// well as the case where it wasn't met.  These cases may truncate the
	// interval.
	var whenTrue, whenFalse Interval
	if i.x == "acc" {
		// acc(t+1) = fn(acc(t)) if acc < y
		whenTrue = Interval{Start: maybe.Start, End: Min(maybe.End, ParseInt(i.y)-1)}
		whenFalse = Interval{Start: Max(acc.Start, ParseInt(i.y)), End: acc.End}
	}
	if i.x != "acc" {
		// acc(t+1) = fn(acc(t)) if x < acc
		whenTrue = Interval{Start: Max(maybe.Start, ParseInt(i.x)+1), End: maybe.End}
		whenFalse = Interval{Start: acc.Start, End: Min(acc.End, ParseInt(i.x))}
	}

	var undone []Interval
	if whenTrue.Start <= whenTrue.End {
		undone = append(undone, whenTrue)
	}
	if whenFalse.Start <= whenFalse.End {
		undone = append(undone, whenFalse)
	}
	return undone
}

func InputToInstructions() []Instruction {
	return in.LinesToS(func(in in.Scanner[Instruction]) Instruction {
		var fields = in.Fields()
		var a, op, b = fields[2], fields[3], fields[4]

		if len(fields) == 5 {
			return Instruction{Kind: "normal", a: a, op: op, b: b}
		}

		var x, y = fields[6], fields[8]
		if fields[7] == ">" {
			x, y = y, x
		}
		return Instruction{Kind: "conditional", a: a, op: op, b: b, x: x, y: y}
	})
}
