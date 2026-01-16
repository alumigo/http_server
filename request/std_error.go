package request

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/http_server/decoders"
	"github.com/samber/lo"
)

type StdErrorOption[Data any] struct {
	Method string
	Path   string
	//BodyT     factory.Factory[Data]
	Decoders []decoder.DecoderT[Data]
}

type StdError[Data any] struct {
	//method string
	//path   string
	//body           factory.Factory[Data]
	decoders *decoders.Cached[Data]
	//acceptable     *decoder.Acceptable[Data]
	hasBodyDecoder bool
}

func NewStdError[Data any](
	option StdErrorOption[Data],
) *StdError[Data] {

	return NewStdErrorParam[Data](
		//option.Method,
		//option.Path,
		//option.BodyT,
		option.Decoders,
	)
}

func NewStdErrorParam[Data any](
	//method string,
	//path string,
	//body factory.Factory[Data],
	decoders []decoder.DecoderT[Data],
) *StdError[Data] {

	result := &StdError[Data]{}
	result.SetDecoders(decoders)
	//result.SetPath(path)
	//result.SetMethod(method)
	//result.SetBody(body)
	return result
}

func (receiver *StdError[Data]) SetDecoders(Decoders []decoder.DecoderT[Data]) {

	//receiver.decoders = decoders
	receiver.decoders = decoders.NewCached[Data](Decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[decoder.DecoderT[Data]](Decoders, nil, func(item decoder.DecoderT[Data]) bool {
		return item.Source() == component.Body
	}) != nil
}

func (receiver *StdError[Data]) Decoders() []decoder.DecoderT[Data] {

	return receiver.decoders.Decoders()
}

//func (receiver *StdError[BodyT]) SetMethod(method string) {
//
//	receiver.method = method
//}
//
//func (receiver *StdError[BodyT]) Method() string {
//
//	return receiver.method
//}
//
//func (receiver *StdError[BodyT]) SetPath(path string) {
//
//	receiver.path = path
//}
//
//func (receiver *StdError[BodyT]) Path() string {
//
//	return receiver.path
//}

func (receiver *StdError[Req]) Handle(data Req, req *http.Request) (Req, error) {

	//data := receiver.BodyT()

	result, err := receiver.decoders.Decode(req, data)
	if err != nil {
		return data, err
	}

	return result, nil
}
