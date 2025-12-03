package request

import (
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/decoder"
)

//type OptRequest[Data any] struct {
//	Method   string
//	Path     string
//	Body     factory.Factory[Data]
//	Decoders []decoder.Decoder[Data]
//}

type StdRequest[Data any] struct {
	StdBase[Data]
	method string
	path   string
	//body           factory.Factory[Data]
	//decoders       *decoders.Cached[Data]
	//hasBodyDecoder bool
}

//func NewRequestOpt[Data any](
//	option OptRequest[Data],
//) *StdRequest[Data] {
//
//	return NewRequest[Data](
//		option.Method,
//		option.Path,
//		NewBase[Data](
//			option.Body,
//			option.Decoders,
//		),
//	)
//}

func NewRequest[Data any](
	method string,
	path string,
	body factory.Factory[Data],
	decoders []decoder.Decoder[Data],
) *StdRequest[Data] {

	result := &StdRequest[Data]{}
	result.SetBody(body)
	result.SetDecoders(decoders)
	result.SetPath(path)
	result.SetMethod(method)
	return result
}

//
//func (receiver *StdRequest[Data]) SetDecoders(Decoders []decoder.Decoder[Data]) {
//
//	data := receiver.Body()
//	for _, Decoder := range Decoders {
//		// TODO HANDLE ERROR
//		Decoder.Initialize(data)
//	}
//
//	receiver.decoders = decoders.NewCached(Decoders)
//	//receiver.decoders = decoder.NewAcceptable[Data](decoders)
//	receiver.hasBodyDecoder = lo.FindOrElse[decoder.Decoder[Data]](Decoders, nil, func(item decoder.Decoder[Data]) bool {
//		return item.Source() == component.Body
//	}) != nil
//
//}
//
//func (receiver *StdRequest[Data]) Decoders() []decoder.Decoder[Data] {
//
//	return receiver.decoders.Decoders()
//}

// func (receiver *StdRequest[Data]) SetBody(body factory.Factory[Data]) {
//
//		receiver.body = body
//	}
//
// func (receiver *StdRequest[Data]) Body() Data {
//
//		return receiver.body.New()
//	}
func (receiver *StdRequest[Body]) SetMethod(method string) {

	receiver.method = method
}

func (receiver *StdRequest[Body]) Method() string {

	return receiver.method
}

func (receiver *StdRequest[Body]) SetPath(path string) {

	receiver.path = path
}

func (receiver *StdRequest[Body]) Path() string {

	return receiver.path
}

//func (receiver *StdRequest[Req]) Handle(req *http.Request) (result Req, err error) {
//
//	result = receiver.Body()
//
//	result, err = receiver.decoders.Decode(req, result)
//	if err != nil {
//		return
//	}
//
//	return
//
//	//return decoder.Decodes(decoders, req, data)
//}
