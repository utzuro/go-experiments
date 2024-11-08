package main

type Original struct{}

func checkOriginalness(target Original) {}

// Alias creates an indistinguishable type
type Clone = Original

// Type definition produces a new type that is distinct
type BadClone Original

func main() {
	var kage Clone
	checkOriginalness(kage)
	// var kigi BadClone
	// checkOriginalness(kigi) //cannot use kigi
}
