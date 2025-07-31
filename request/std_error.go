package http_server_request

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/decoder"
	"github.com/aeralia/http_server/decoders"
	"github.com/samber/lo"
	"net/http"
)

type StdErrorOption[Data any] struct {
	Method string
	Path   string
	//Body     factory.Factory[Data]
	Decoders []http_server_decoder.Decoder[Data]
}

type StdError[Data any] struct {
	//method string
	//path   string
	//body           factory.Factory[Data]
	decoders *http_server_decoders.Cached[Data]
	//acceptable     *decoder.Acceptable[Data]
	hasBodyDecoder bool
}

func NewStdError[Data any](
	option StdErrorOption[Data],
) *StdError[Data] {

	return NewStdErrorParam[Data](
		//option.Method,
		//option.Path,
		//option.Body,
		option.Decoders,
	)
}

func NewStdErrorParam[Data any](
	//method string,
	//path string,
	//body factory.Factory[Data],
	decoders []http_server_decoder.Decoder[Data],
) *StdError[Data] {

	result := &StdError[Data]{}
	result.SetDecoders(decoders)
	//result.SetPath(path)
	//result.SetMethod(method)
	//result.SetBody(body)
	return result
}

func (receiver *StdError[Data]) SetDecoders(Decoders []http_server_decoder.Decoder[Data]) {

	//receiver.decoders = decoders
	receiver.decoders = http_server_decoders.NewCached[Data](Decoders)
	receiver.hasBodyDecoder = lo.FindOrElse[http_server_decoder.Decoder[Data]](Decoders, nil, func(item http_server_decoder.Decoder[Data]) bool {
		return item.Source() == http_server_component.Body
	}) != nil
}

func (receiver *StdError[Data]) Decoders() []http_server_decoder.Decoder[Data] {

	return receiver.decoders.Decoders()
}

//func (receiver *StdError[Body]) SetMethod(method string) {
//
//	receiver.method = method
//}
//
//func (receiver *StdError[Body]) Method() string {
//
//	return receiver.method
//}
//
//func (receiver *StdError[Body]) SetPath(path string) {
//
//	receiver.path = path
//}
//
//func (receiver *StdError[Body]) Path() string {
//
//	return receiver.path
//}

func (receiver *StdError[Req]) Handle(data Req, req *http.Request) (Req, error) {

	//data := receiver.Body()

	result, err := receiver.decoders.Decode(req, data)
	if err != nil {
		return data, err
	}

	return result, nil
}
