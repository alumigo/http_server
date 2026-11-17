package errors

import (
	"fmt"

	"github.com/alumigo/errors"
)

type Unhandled struct {
	errors.PreviousError
}

func NewUnhandled(previous error) error {

	if previous == nil {
		return nil
	}

	result := &Unhandled{}
	result.Previous = previous
	return result
}

func (e *Unhandled) Error() string {

	return fmt.Sprintf("Unhandled error: %s", e.PreviousError.Error())
}
