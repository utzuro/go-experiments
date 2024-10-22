/***********************************************
Understanding context in Golang
------------------------------------------------
Ref:
	- https://blog.meain.io/2024/golang-context/
	- https://go.dev/blog/context-and-structs
------------------------------------------------
************************************************/

package main

import (
	"context"
	"fmt"
	"time"
)

type emptyCtx struct{}

func (emptyCtx) Deadline() (deadline time.Time, ok bool) {
	return time.Time{}, false
}

func (emptyCtx) Done() <-chan struct{} {
	return nil
}

func (emptyCtx) Err() error {
	return nil
}

func (emptyCtx) Value(key any) any {
	return nil
}

func printContextExample() {
	todo := context.TODO()
	fmt.Println("Here what happenes when you print todo context: ", todo)

	background := context.Background()
	fmt.Println("Here what happenes when you print todo context: ", background)
}

func main() {

	var empty emptyCtx
	err := checkCtx(empty)
	if err != nil {
		fmt.Printf("Check context failed: %v", err)
	}

	// context prining
	printContextExample()
}

func checkCtx(_ context.Context) error {
	return nil
}
