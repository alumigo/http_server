package decoder

import (
	"net/http"

	"github.com/aeralia/errors/errors"
)

type ComposeDecoderParam[Target any] interface {
	DecodeT(*http.Request, Target) (Target, error)
}

type ComposeDecoder[Target any] struct {
	decoder ComposeDecoderParam[Target]
}

//func NewComposeDecoder[Target any](
//	decoder ComposeDecoderParam[Target],
//) *ComposeDecoder[Target] {
//	return &ComposeDecoder[Target]{
//		decoder: decoder,
//	}
//}

func (this *ComposeDecoder[Target]) Decode(r *http.Request, a any) (any, error) {

	asserted, ok := a.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), a, nil)
	}

	return this.decoder.DecodeT(r, asserted)

}
