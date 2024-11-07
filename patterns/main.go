package main

import "fmt"

func main() {
	spec := CatSpesification{office}

	items := []Item{
		{"Pen", office},
		{"Knife", outdoors},
		{"Tent", outdoors},
		{"keyboard", office},
	}

	filtered := Filter(items, spec)

	fmt.Println("List of requested items:")
	for i, item := range filtered {
		fmt.Printf("%d. %s - %s;\n", i, item.name, item.cat)
	}
}
