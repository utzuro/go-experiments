package main

import "fmt"

// only predifined types: any and comparable

func try[T int | float64](v T) bool {
	return v == 1
}

func tryTheTry() {
	var _ float32 = 3
	_ = try(3.0)
}

// but you can use constraints package for more
// import "golang.org/x/exp/constraints"

// you can use interface directly, but not interface arrays
type HasName interface {
	Name() string
}

func test[T HasName](v T) bool {
	fmt.Println(v.Name())
	return true
}

func add[T ~int](a, b T) T {
	return a + b
}

type pair[T ~int] struct {
	a T
	b T
}

func newPair[T ~int](a, b T) pair[T] {
	return pair[T]{a: a, b: b}
}

func notmain() {

	p := pair[int]{a: 3, b: 3} // int has to be defined

	result := add(p.a, p.b)
	fmt.Println(result)

}
