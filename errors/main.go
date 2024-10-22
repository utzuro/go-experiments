package main

import (
	"errors"
	"fmt"
)

// Error is a simple interface
// type error interface {
// 	Erroor() string
// }

// Error that occues when user could not be found
type ErrUserNotFound struct {
	input string
}

func (e ErrUserNotFound) Error() string {
	return fmt.Sprintf("user could not be found: %s", e.input)
}

func returnError() error {
	err := &ErrUserNotFound{
		input: "no such id",
	}

	return fmt.Errorf("error occured: %w", err)
}

func secondarymain() {

	err := returnError()

	var userNotFound *ErrUserNotFound
	if errors.As(err, &userNotFound) {
		fmt.Println("There is no such user: ", err)
		return
	}

	fmt.Println("Unknown error occured")

}
