package decoder

import (
	"net/http"

	"github.com/aeralia/errors/errors"
)

type Error[Target error] struct {
	DecoderT[Target]
}

func NewError[Target error](
	decoder DecoderT[Target],
) *Error[Target] {

	return &Error[Target]{
		DecoderT: decoder,
	}
}

func (this *Error[Target]) Unwrap() any {

	return this.DecoderT
}

func (this *Error[Target]) Decode( /*rr Request,*/ r *http.Request, e error) (error, error) {

	asserted, ok := e.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), e, nil)
	}

	return this.DecoderT.DecodeT( /*rr,*/ r, asserted)

}
