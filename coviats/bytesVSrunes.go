/*
Somehow unexpected behavior when using len() on strings in Go:
len() returns the number of bytes, not runes, while range iterates over runes, not bytes.
*/

package main

import (
	. "fmt"
)

func compare() {
	s := "Hello, 世界"
	Println(countRunes(s)) // 7
	Println(countBytes(s)) // 13
	iterateRunes(s)
}

// len returns the length of a string in bytes, not runes
func countBytes(s string) int {
	return len(s)
}

func countRunes(s string) int {
	return len([]rune(s))
}

func iterateRunes(s string) {
	for i, r := range s {
		Printf("%d: %q\n", i, r)
	}
}
