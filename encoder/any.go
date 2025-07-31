package http_server_encoder

import (
	"github.com/aeralia/errors/errors"
)

type Any[Target any] struct {
	Encoder[Target]
}

func NewAny[Target any](
	encoder Encoder[Target],
) *Any[Target] {

	return &Any[Target]{
		Encoder: encoder,
	}
}

func (this *Any[Target]) Encode(p Parameter[any]) error {

	asserted, ok := p.Data.(Target)
	if !ok {
		return errors.NewTypeFromValue(*new(Parameter[Target]), p, nil)
	}

	return this.Encoder.Encode(ParameterWithData(p, asserted))

}

func (this *Any[Target]) Unwrap() any {

	return this.Encoder
}
