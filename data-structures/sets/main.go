package main

import (
	"fmt"
)

// --------------------------------------------

type set map[string]struct{}

func newSet() set {
	return make(map[string]struct{})
}

// なんでポインターにする必要ないの?
func (s set) add(v string) {
	s[v] = struct{}{}
}

func (s set) delete(v string) {
	delete(s, v)
}

func (s set) exists(v string) bool {
	_, ok := s[v]
	return ok
}

func (s set) printAll() {
	// fmt.Println(s)
	for item, _ := range s {
		fmt.Println(item)
	}
}

// --------------------------------------------

func main() {

	s := newSet()
	s.add("aragorn")
	s.add("gendalf")
	fmt.Println(s.exists("gendalf"))

	s.delete("gendalf")
	s.exists("gendalf")
	fmt.Println(s.exists("gendalf"))

	s.add("arven")
	s.add("bilbo")
	s.add("boromir")
	s.add("elrond")
	s.printAll()
}
