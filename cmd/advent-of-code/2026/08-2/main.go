package main

import (
	"fmt"

	. "github.com/bbeck/puzzles/lib"
	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var seed, start, length = InputToParameters()
	start += 100000000000000

	var bs []byte
	for n := range length {
		bs = append(bs, Lookup(seed, start-1+n))
	}
	fmt.Printf("%s\n", bs)
}

func Lookup(seed []byte, idx int) byte {
	if idx < len(seed) {
		return seed[idx]
	}

	// Each step appends a block of characters to the string.  A step n reads
	// `n` characters (a window) from the string and appends them reversed.
	//
	// For example:
	//   step=0: s=abcde
	//   step=1: window=s[0:1]=a, s=abcde | a
	//   step=2: window=s[1:3]=bc, s=abcdea | cb
	//   step=3: window=s[2:5]=cde, s=abcdeacb | edc
	//   step=4: window=s[3:7]=deac, s=abcdeacbedc | caed
	//   step=5: window=s[4:9]=eacbe, s=abcdeacbedccaed | ebcae
	//
	// From this we can conclude that each step `n`'s window starts at index `n-1`
	// and ends at index `2n-2`.

	// Each block grows in length by 1.  So we know the block for our index is
	// the one where:
	//   len(seed) + (block-1)*block/2 <= idx < len(seed) + block*(block+1)/2
	var block int
	for len(seed)+block*(block+1)/2 <= idx {
		block++
	}

	// The offset in a block of the character we care about.
	var offset = idx - len(seed) - (block-1)*block/2

	// Now we need to compute the source index of the character at our `offset`.
	// As shown above, each window ends at index: 2*block-2.  We'll start there
	// and then go back `offset` more characters.
	var source = 2*block - 2 - offset

	return Lookup(seed, source)
}

func InputToParameters() ([]byte, int, int) {
	var seed = in.Split(": ")[1]
	var start = ParseInt(in.Split(": ")[1])
	var length = ParseInt(in.Split(": ")[1])
	return []byte(seed), start, length
}
