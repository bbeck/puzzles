package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var sum int
	for i, line := range in.Lines() {
		sum += (i + 1) * len(Compress(line))
	}
	fmt.Println(sum)
}

func Compress(line string) string {
	var stream []Token

	// Step 1 - run length encoding
	var current byte
	var count int
	for i := range line {
		ch := line[i]
		if current != ch && current != 0 {
			stream = append(stream, Token{string(current), fmt.Sprintf("%c%d", current, count)})
			count = 0
		}
		current = ch
		count++
	}
	stream = append(stream, Token{string(current), fmt.Sprintf("%c%d", current, count)})

	// Step 2 - dictionary encode tuples, most savings to least savings
	var fc FrequencyCounter[Token]
	for _, token := range stream {
		fc.Add(token)
	}

	saves := func(entry FrequencyCount[Token]) int {
		L := len(entry.Value.Compressed)
		n := entry.Count
		return n*L - L - n
	}

	var entries = fc.Entries()
	slices.SortFunc(entries, func(a, b FrequencyCount[Token]) int {
		return cmp.Compare(saves(b), saves(a))
	})

	const letters = "abcdefghijklmnopqrstuvwxyz"
	var mapped []Token
	var savings int
	for _, entry := range entries {
		if saved := saves(entry); saved > 0 {
			mapped = append(mapped, entry.Value)
			savings += saved
		}
		if len(mapped) == len(letters) {
			break
		}
	}

	// Each mapped entry saves something, but we need to make sure that together
	// they save more than the overhead of the ;; separator.
	if savings < 2 {
		mapped = nil
	}

	// Step 3 - construct the compressed line
	var sb strings.Builder

	// write the header if we've mapped tokens
	var dictionary = make(map[Token]string)
	if len(mapped) > 0 {
		for i, token := range mapped {
			sb.WriteString(token.Compressed)
			dictionary[token] = string(letters[i])
		}
		sb.WriteString(";;")
	}

	// write the message
	for _, token := range stream {
		if letter, ok := dictionary[token]; ok {
			sb.WriteString(letter)
			continue
		}
		sb.WriteString(token.Compressed)
	}
	return sb.String()
}

type Token struct {
	Original   string
	Compressed string
}
