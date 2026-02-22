package request

import (
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/decoder"
)

//type OptRequest[Data any] struct {
//	Method   string
//	Path     string
//	BodyT     factory.Factory[Data]
//	DecodersT []decoder.DecoderT[Data]
//}

type StdRequest[Data any] struct {
	StdBase[Data]
	method string
	path   string

	WrapRequest[Data]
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
//			option.BodyT,
//			option.DecodersT,
//		),
//	)
//}

func NewRequest[Data any](
	method string,
	path string,
	body body.Factory[Data],
	decoders ...decoder.DecoderT[Data],
) *StdRequest[Data] {

	result := &StdRequest[Data]{}

	result.WrapRequest = WrapRequest[Data]{
		WrapRequestSubject: result,
	}
	result.SetBodyFactory(body)
	result.SetDecoders(decoders)
	result.SetPath(path)
	result.SetMethod(method)
	return result
}

//
//func (receiver *StdRequest[Data]) SetDecoders(DecodersT []decoder.DecoderT[Data]) {
//
//	data := receiver.BodyT()
//	for _, DecoderT := range DecodersT {
//		// TODO HANDLE ERROR
//		DecoderT.Initialize(data)
//	}
//
//	receiver.decoders = decoders.NewCached(DecodersT)
//	//receiver.decoders = decoder.NewAcceptable[Data](decoders)
//	receiver.hasBodyDecoder = lo.FindOrElse[decoder.DecoderT[Data]](DecodersT, nil, func(item decoder.DecoderT[Data]) bool {
//		return item.Source() == component.BodyT
//	}) != nil
//
//}
//
//func (receiver *StdRequest[Data]) DecodersT() []decoder.DecoderT[Data] {
//
//	return receiver.decoders.DecodersT()
//}

// func (receiver *StdRequest[Data]) SetBody(body factory.Factory[Data]) {
//
//		receiver.body = body
//	}
//
// func (receiver *StdRequest[Data]) BodyT() Data {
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

//func (receiver *StdRequest[Req]) HandleT(req *http.RequestT) (result Req, err error) {
//
//	result = receiver.BodyT()
//
//	result, err = receiver.decoders.DecodeT(req, result)
//	if err != nil {
//		return
//	}
//
//	return
//
//	//return decoder.Decodes(decoders, req, data)
//}
