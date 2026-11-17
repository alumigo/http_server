package errors

import (
	"fmt"

	"github.com/alumigo/errors"
)

func IsMultipart(err error) (instance *Multipart, ok bool) {

	instance, ok = err.(*Multipart)
	return
}

type Multipart struct {
	errors.PreviousError
}

func NewMultipartError(previous error) error {

	if previous == nil {
		return nil
	}

	result := &Multipart{}
	result.Previous = previous
	return result
}

func (e *Multipart) Error() string {

	return fmt.Sprintf("Multipart error: %s", e.PreviousError.Error())
}
