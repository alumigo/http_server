package decoder

import (
	"net/http"
)

type ComposeDecoderParam[Target any] interface {
	DecodeT(*http.Request, Target) (Target, error)
}

type ComposeDecoder[Target any] struct {
	DecoderT[Target]
}

func (this ComposeDecoder[Target]) Decode(r *http.Request, a any) (any, error) {

	return DecodeFromTyped[Target](this.DecoderT, r, a)

}
