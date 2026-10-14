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
	decoders decoder.DecoderT[Data],
) *Base[Data] {

	result := &Base[Data]{}
	result.WrapRequest = WrapRequest[Data]{
		ComposeFromTyped: result,
	}
	result.SetBodyFactory(body)
	result.SetDecoders(decoders)
	return result
}

func (receiver *Base[Data]) SetDecoders(Decoders decoder.DecoderT[Data]) {

	receiver.decoders = decoder.NewCached(Decoders)

	receiver.hasBodyDecoder = slices.Contains(Decoders.Components(), component.Body)

	//receiver.hasBodyDecoder = lo.FindOrElse[decoder.DecoderT[Data]](Decoders, nil, func(item decoder.DecoderT[Data]) bool {
	//	return slices.Contains(item.Source(), component.Body)
	//}) != nil

}

func (receiver *Base[Data]) DecoderT() decoder.DecoderT[Data] {

	return receiver.decoders.DecoderT()
}

func (receiver *Base[Data]) SetBodyFactory(body function.Factory[Data]) {

	receiver.body = body
}

func (receiver *Base[Data]) BodyT() Data {

	return receiver.body()
}

func (receiver *Base[Req]) HandleT(req *http.Request) (result Req, err error) {

	result = receiver.BodyT()

	result, err = receiver.decoders.DecodeT(req, result)
	if err != nil {
		return
	}

	return

}
