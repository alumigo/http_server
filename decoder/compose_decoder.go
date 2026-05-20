package decoder

import (
	"net/http"

	"github.com/aeralia/errors/errors"
)

type ComposeDecoderParam[Target any] interface {
	DecodeT( /*Request,*/ *http.Request, Target) (Target, error)
}

type ComposeDecoder[Target any] struct {
	Decoder ComposeDecoderParam[Target]
}

func (this *ComposeDecoder[Target]) Decode(r *http.Request, a any) (any, error) {

	asserted, ok := a.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), a, nil)
	}

	return this.Decoder.DecodeT(r, asserted)

}
