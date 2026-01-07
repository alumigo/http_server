package request

import (
	"net/http"

	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/http_server/decoders"
	"github.com/samber/lo"
)

//type OptBase[Data any] struct {
//	Body     factory.Factory[Data]
//	Decoders []decoder.Decoder[Data]
//}

type StdBase[Data any] struct {
	body           factory.Factory[Data]
	decoders       *decoders.Cached[Data]
	hasBodyDecoder bool
}

//func NewBaseOpt[Data any](
//	option OptBase[Data],
//) *StdBase[Data] {
//
//	return NewBase[Data](
//		option.Body,
//		option.Decoders,
//	)
//}

func NewBase[Data any](
	body factory.Factory[Data],
	decoders []decoder.Decoder[Data],
) *StdBase[Data] {

	result := &StdBase[Data]{}
	result.SetBody(body)
	result.SetDecoders(decoders)
	return result
}

func (receiver *StdBase[Data]) SetDecoders(Decoders []decoder.Decoder[Data]) {

	//data := receiver.Body()
	//for _, Decoder := range Decoders {
	//	// TODO HANDLE ERROR
	//	//Decoder.Initialize(data)
	//}

	receiver.decoders = decoders.NewCached(Decoders)
	//receiver.decoders = decoder.NewAcceptable[Data](decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[decoder.Decoder[Data]](Decoders, nil, func(item decoder.Decoder[Data]) bool {
		return item.Source() == component.Body
	}) != nil

}

func (receiver *StdBase[Data]) Decoders() []decoder.Decoder[Data] {

	return receiver.decoders.Decoders()
}

func (receiver *StdBase[Data]) SetBody(body factory.Factory[Data]) {

	receiver.body = body
}

func (receiver *StdBase[Data]) Body() Data {

	return receiver.body.New()
}

func (receiver *StdBase[Req]) Handle(req *http.Request) (result Req, err error) {

	result = receiver.Body()

	result, err = receiver.decoders.Decode(req, result)
	if err != nil {
		return
	}

	return

	//return decoder.Decodes(decoders, req, data)
}
