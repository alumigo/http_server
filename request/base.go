package request

import (
	"net/http"
	"slices"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/decoder"
)

type Base[Data any] struct {
	body           function.Factory[Data]
	decoders       *decoder.Cached[Data]
	hasBodyDecoder bool

	WrapRequest[Data]
}

func NewBase[Data any](
	body function.Factory[Data],
	decoders decoder.Decoder[Data],
) *Base[Data] {

	result := &Base[Data]{}
	result.WrapRequest = WrapRequest[Data]{
		ComposeFromTyped: result,
	}
	result.SetBodyFactory(body)
	result.SetDecoders(decoders)
	return result
}

func (receiver *Base[Data]) SetDecoders(Decoders decoder.Decoder[Data]) {

	receiver.decoders = decoder.NewCached(Decoders)

	receiver.hasBodyDecoder = slices.Contains(Decoders.Components(), component.Body)

}

func (receiver *Base[Data]) Decoder() decoder.Decoder[Data] {

	return receiver.decoders.DecoderT()
}

func (receiver *Base[Data]) SetBodyFactory(body function.Factory[Data]) {

	receiver.body = body
}

func (receiver *Base[Data]) Body() Data {

	return receiver.body()
}

func (receiver *Base[Req]) Handle(req *http.Request) (result Req, err error) {

	result = receiver.Body()

	result, err = receiver.decoders.Decode(req, result)
	if err != nil {
		return
	}

	return

}
