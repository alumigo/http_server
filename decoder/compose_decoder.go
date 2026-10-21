package decoder

import (
	"net/http"
)

//type ComposeDecoderParam[Target any] interface {
//	DecodeT(*http.Request, Target) (Target, error)
//}

type ComposeDecoder[Target any] struct {
	Decoder[Target]
}

func (this ComposeDecoder[Target]) DecodeAny(r *http.Request, a any) (any, error) {

	return DecodeFromTyped[Target](this.Decoder, r, a)

}
