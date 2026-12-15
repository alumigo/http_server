package errors

import (
	"fmt"

	"github.com/alumigo/errors"
)

type Input struct {
	errors.PreviousError
}

func NewInputOrNil(previous error) error {

	if previous == nil {
		return nil
	}

	return NewInput(previous)
}

func NewInput(previous error) error {

	result := &Input{}
	result.Previous = previous
	return result
}

func (e *Input) Error() string {

	return fmt.Sprintf("Input error: %s", e.PreviousError.Error())
}
