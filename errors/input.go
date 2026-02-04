package errors

import "github.com/aeralia/errors/errors"

type Input struct {
	errors.PreviousError
}

func NewInput(previous error) error {

	if previous == nil {
		return nil
	}

	result := &Input{}
	result.Previous = previous
	return result
}
