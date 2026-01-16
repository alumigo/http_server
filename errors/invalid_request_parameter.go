package errors

import "github.com/aeralia/errors/errors"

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
