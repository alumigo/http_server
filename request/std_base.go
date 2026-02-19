package request

import (
	"net/http"

	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/http_server/decoders"
	"github.com/samber/lo"
)

//type OptBase[Data any] struct {
//	BodyT     factory.Factory[Data]
//	DecodersT []decoder.DecoderT[Data]
//}

type StdBase[Data any] struct {
	body           body.Factory[Data]
	decoders       *decoders.Cached[Data]
	hasBodyDecoder bool

	WrapRequest[Data]
}

//func NewBaseOpt[Data any](
//	option OptBase[Data],
//) *StdBase[Data] {
//
//	return NewBase[Data](
//		option.BodyT,
//		option.DecodersT,
//	)
//}

func NewBase[Data any](
	body body.Factory[Data],
	decoders []decoder.DecoderT[Data],
) *StdBase[Data] {

	result := &StdBase[Data]{}
	result.WrapRequest = WrapRequest[Data]{
		WrapRequestSubject: result,
	}
	result.SetBodyFactory(body)
	result.SetDecoders(decoders)
	return result
}

func (receiver *StdBase[Data]) SetDecoders(Decoders []decoder.DecoderT[Data]) {

	//data := receiver.BodyT()
	//for _, DecoderT := range DecodersT {
	//	// TODO HANDLE ERROR
	//	//DecoderT.Initialize(data)
	//}

	receiver.decoders = decoders.NewCached(Decoders)
	//receiver.decoders = decoder.NewAcceptable[Data](decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[decoder.DecoderT[Data]](Decoders, nil, func(item decoder.DecoderT[Data]) bool {
		return item.Source() == component.Body
	}) != nil

}

func (receiver *StdBase[Data]) DecodersT() []decoder.DecoderT[Data] {

	return receiver.decoders.Decoders()
}

func (receiver *StdBase[Data]) SetBodyFactory(body body.Factory[Data]) {

	receiver.body = body
}

func (receiver *StdBase[Data]) BodyT() Data {

	return receiver.body()
}

func (receiver *StdBase[Req]) HandleT(req *http.Request) (result Req, err error) {

	result = receiver.BodyT()

	result, err = receiver.decoders.Decode(req, result)
	if err != nil {
		return
	}

	return

	//return decoder.Decodes(decoders, req, data)
}
