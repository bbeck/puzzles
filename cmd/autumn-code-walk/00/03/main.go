package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/bbeck/puzzles/lib/in"
)

func main() {
	var sum int
	for id, fingerprint := range InputToFingerprints() {
		sum += id * fingerprint
	}
	fmt.Println(sum)
}

func InputToFingerprints() []int {
	r := base64.NewDecoder(base64.StdEncoding, bytes.NewBuffer(in.Bytes()))
	bs, _ := io.ReadAll(r)
	s := in.Scanner[any](bs)

	// Magic number
	s.Line()

	n := s.Int()
	var offsets []int
	for range n {
		offsets = append(offsets, s.Int())
	}

	var fingerprints []int
	for _, offset := range offsets {
		_, fingerprint := Fingerprint(bs[offset:])
		fingerprints = append(fingerprints, fingerprint)
	}
	return fingerprints
}

func Fingerprint(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)

	if _, ok := digits[bs[0]]; ok || bs[0] == '+' || bs[0] == '-' {
		return FingerprintInteger(bs)
	}

	if bs[0] == '"' {
		return FingerprintString(bs)
	}

	if bytes.HasPrefix(bs, []byte("true")) || bytes.HasPrefix(bs, []byte("false")) {
		return FingerprintBoolean(bs)
	}

	if bytes.HasPrefix(bs, []byte("nil")) {
		return FingerprintNil(bs)
	}

	if bs[0] == '{' {
		return FingerprintMap(bs)
	}

	if bs[0] == '[' {
		return FingerprintArray(bs)
	}

	panic(fmt.Errorf("unreachable: %s", bs[:10]))
}

func Whitespace(bs []byte) []byte {
	for {
		if bs[0] != ' ' && bs[0] != '\n' {
			break
		}
		bs = bs[1:]
	}
	return bs
}

func Expect(bs []byte, token string) []byte {
	bs = Whitespace(bs)
	if !bytes.HasPrefix(bs, []byte(token)) {
		panic(fmt.Errorf("expected %s, got %s", token, bs[:len(token)]))
	}

	return bs[len(token):]
}

func FingerprintInteger(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)

	if bs[0] == '+' || bs[0] == '-' {
		bs = bs[1:]
	}

	var n int
	for {
		digit, ok := digits[bs[0]]
		if !ok {
			break
		}

		n = n*10 + digit
		bs = bs[1:]
	}
	return bs, n
}

func FingerprintString(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)
	bs = Expect(bs, "\"")

	var length int
loop:
	for {
		switch bs[0] {
		case '\\':
			bs = bs[2:]
			length++

		case '"':
			break loop

		default:
			bs = bs[1:]
			length++
		}
	}

	bs = Expect(bs, "\"")
	return bs, length
}

func FingerprintBoolean(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)

	switch {
	case bytes.HasPrefix(bs, []byte("true")):
		return bs[4:], 1

	case bytes.HasPrefix(bs, []byte("false")):
		return bs[5:], 0

	default:
		panic(fmt.Errorf("expected true or false, got %s", string(bs[:5])))
		return bs, -1
	}
}

func FingerprintNil(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)
	bs = Expect(bs, "nil")
	return bs, 31
}

func FingerprintArray(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)
	bs = Expect(bs, "[")
	bs = Whitespace(bs)

	// It's possible the array is empty
	if bs[0] == ']' {
		bs = bs[1:]
		return bs, 1
	}

	var sum = 1
	for {
		var n int
		bs, n = Fingerprint(bs)
		sum += n

		if bs[0] == ']' {
			break
		}

		bs = Expect(bs, ";")
	}

	bs = Expect(bs, "]")
	return bs, sum
}

func FingerprintMap(bs []byte) ([]byte, int) {
	bs = Whitespace(bs)
	bs = Expect(bs, "{")
	bs = Whitespace(bs)

	// It's possible the map is empty
	if bs[0] == '}' {
		bs = bs[1:]
		return bs, 3
	}

	var sum = 3
	for {
		var key, value int

		// key
		bs, key = Fingerprint(bs)

		bs = Expect(bs, "=>")

		// value
		bs, value = Fingerprint(bs)
		sum += key * value

		bs = Whitespace(bs)

		if bs[0] == '}' {
			break
		}
	}

	bs = Expect(bs, "}")
	return bs, sum
}

var digits = map[byte]int{
	'0': 0, '1': 1, '2': 2, '3': 3, '4': 4,
	'5': 5, '6': 6, '7': 7, '8': 8, '9': 9,
}
