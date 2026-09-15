package errors

import errors "github.com/alumigo/errors"

type InvalidRequestParameter struct {
	errors.PreviousError
}

func NewInvalidRequestParameter(err error) *InvalidRequestParameter {

	return &InvalidRequestParameter{
		PreviousError: errors.PreviousError{
			Previous: err,
		},
	}
}
