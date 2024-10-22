package main

import (
	"errors"
	"fmt"
)

// custom error
type UserNotFoundError struct {
	msg string
}

func (e UserNotFoundError) Error() string {
	return fmt.Sprintf("User not found: %s", e.msg)
}

// return error
func returnsError() error {
	var userNotFoundError = UserNotFoundError{msg: "id not found"}
	return fmt.Errorf("returnsError failed: %w", userNotFoundError)
}

func main() {

	err := returnsError()

	// userNotFoundError := &UserNotFoundError{}
	var userNotFoundError *UserNotFoundError

	if errors.As(err, &userNotFoundError) {
		fmt.Println("User not foundのエラーもらった: ", userNotFoundError)
	}

}
