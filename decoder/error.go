package http_server_decoder

import (
	"github.com/aeralia/errors/errors"
	"net/http"
)

type Error[Target error] struct {
	Decoder[Target]
}

func NewError[Target error](
	decoder Decoder[Target],
) *Error[Target] {

	return &Error[Target]{
		Decoder: decoder,
	}
}

func (this *Error[Target]) Unwrap() any {

	return this.Decoder
}

func (this *Error[Target]) Decode(r *http.Request, e error) (error, error) {

	asserted, ok := e.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), e, nil)
	}

	return this.Decoder.Decode(r, asserted)

}
