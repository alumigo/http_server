package http_server_decoder

import (
	"github.com/aeralia/errors/errors"
	"net/http"
)

type Any[Target any] struct {
	Decoder[Target]
}

func NewAny[Target any](
	decoder Decoder[Target],
) *Any[Target] {

	return &Any[Target]{
		Decoder: decoder,
	}
}

func (this *Any[Target]) Unwrap() any {

	return this.Decoder
}

func (this *Any[Target]) Initialize(a any) error {

	asserted, ok := a.(Target)
	if !ok {
		return errors.NewTypeFromValue(*new(Target), a, nil)
	}

	return this.Initialize(asserted)

}

func (this *Any[Target]) Decode(r *http.Request, a any) (any, error) {

	asserted, ok := a.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), a, nil)
	}

	return this.Decoder.Decode(r, asserted)

}
