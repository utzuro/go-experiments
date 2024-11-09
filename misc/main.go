// Some comment
package main

import (
	"errors"
	"fmt"
	"slices"
)

func returnErr() error {
	return errors.New("some error")
}

func main() {
	oldArray := []int{1, 2, 3, 4, 5, 6, 7, 7, 9, 10}
	fmt.Println(oldArray)

	newArray := slices.Delete(oldArray, 2, 3)
	fmt.Println(newArray)

	clear(oldArray[2:])
	fmt.Println(oldArray)

	returnErr()
	fmt.Println("vim-go")
}
