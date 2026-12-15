package transaction

import (
	"github.com/alumigo/validator"
)

type ComposeRequestValidator[R any] struct {
	requestValidators validator.Validators[R]
}

func (this *ComposeRequestValidator[Data]) SetRequestValidator(body ...validator.Validator[Data]) {

	this.requestValidators = body
}

func (this *ComposeRequestValidator[Data]) RequestValidator() (body validator.Validators[Data]) {

	return this.requestValidators
}

func (this *ComposeRequestValidator[Data]) ValidateRequest(data Data) error {

	switch len(this.requestValidators) {
	case 0:
		return nil
	case 1:
		return this.requestValidators[0].Validate(data)
	default:
		return this.requestValidators.Validate(data)
	}
}
