package errors

import errors "github.com/alumigo/errors"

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
