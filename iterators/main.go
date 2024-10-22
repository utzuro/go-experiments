package main

import "fmt"

type Int struct {
	value    int
	visiable bool
}

type Ints []Int

func (ii Ints) All(yield func(Int) bool) bool {
	for _, v := range ii {
		if !yield(v) {
			return false
		}
	}
	return true
}

func main() {
	ints := Ints{{1, true}, {2, false}, {3, true}}
	// for i := range ints.All {
	// 		if i == 3 {
	// 			break
	// 		}
	// 	fmt.Println(i)
	// }

	ints.All(func(n Int) bool {
		if n.value == 3 {
			return false
		}
		fmt.Println(n)
		return true
	})
}
