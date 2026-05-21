package request

import (
	"net/http"

	"github.com/aeralia/function/function"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/samber/lo"
)

type Base[Data any] struct {
	body           function.Factory[Data]
	decoders       *decoder.Cached[Data]
	hasBodyDecoder bool

	WrapRequest[Data]
}

func NewBase[Data any](
	body function.Factory[Data],
	decoders []decoder.DecoderT[Data],
) *Base[Data] {

	result := &Base[Data]{}
	result.WrapRequest = WrapRequest[Data]{
		WrapRequestSubject: result,
	}
	result.SetBodyFactory(body)
	result.SetDecoders(decoders)
	return result
}

func (receiver *Base[Data]) SetDecoders(Decoders []decoder.DecoderT[Data]) {

	receiver.decoders = decoder.NewCached(Decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[decoder.DecoderT[Data]](Decoders, nil, func(item decoder.DecoderT[Data]) bool {
		return item.Source() == component.Body
	}) != nil

}

func (receiver *Base[Data]) DecodersT() []decoder.DecoderT[Data] {

	return receiver.decoders.Decoders()
}

func (receiver *Base[Data]) SetBodyFactory(body function.Factory[Data]) {

	receiver.body = body
}

func (receiver *Base[Data]) BodyT() Data {

	return receiver.body()
}

func (receiver *Base[Req]) HandleT(req *http.Request) (result Req, err error) {

	result = receiver.BodyT()

	result, err = receiver.decoders.Decode(req, result)
	if err != nil {
		return
	}

	return

}
