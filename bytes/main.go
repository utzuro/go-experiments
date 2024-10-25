package main

import (
	"fmt"
	"sync/atomic"
)

func main() {

	const (
		modeRead  = 0b100
		modeWrite = 0b010
		modeExec  = 0b001
	)

	// OR
	// modeRead 	= 100
	// modeWrite = 010
	// result 		= 110

	// AND
	// modeRead 	= 100
	// modeWrite 	= 010
	// result 		= 000

	var mode atomic.Int32
	mode.Store(modeRead)
	old := mode.And(modeWrite)

	fmt.Printf("mode: %b -> %b\n", old, mode.Load())
}
