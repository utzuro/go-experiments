package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var notFoundErr ErrUserNotFound
var anotherErr = fmt.Errorf("another error that shouldn't happen")

func TestSpecificError(t *testing.T) {
	t.Run("test correct error is returned", func(t *testing.T) {
		err := returnError()
		assert.Error(t, notFoundErr, err)
		assert.Error(t, anotherErr, err)
		assert.ErrorIs(t, anotherErr, err)
	})
}
