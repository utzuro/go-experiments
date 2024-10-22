package main

// generics
// interface sugar
// any = comparable

func getComparable[T comparable](v T) bool {
	return v == v
}

func workWithAny[T any](v T) {
	getComparable[int](3) //ok
	getComparable[any](v) // ok but panic
	// getComparable[T](v) // bad
}

func main() {

	val := []int{3, 2}
	workWithAny(3)   // no panic
	workWithAny(val) // panic

}
