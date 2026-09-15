package request

import (
	"github.com/alumigo/function/function"
	"github.com/alumigo/http_server/decoder"
)

type Std[Data any] struct {
	*Base[Data]
	method string
	path   string

	WrapRequest[Data]
}

func NewStd[Data any](
	method string,
	path string,
	body function.Factory[Data],
	decoders ...decoder.DecoderT[Data],
) *Std[Data] {

	result := &Std[Data]{
		Base: NewBase(body, decoders),
	}

	result.WrapRequest = WrapRequest[Data]{
		WrapRequestSubject: result,
	}
	//result.SetBodyFactory(body)
	//result.SetDecoders(decoders)
	result.SetPath(path)
	result.SetMethod(method)
	return result
}

func (receiver *Std[Body]) SetMethod(method string) {

	receiver.method = method
}

func (receiver *Std[Body]) Method() string {

	return receiver.method
}

func (receiver *Std[Body]) SetPath(path string) {

	receiver.path = path
}

func (receiver *Std[Body]) Path() string {

	return receiver.path
}
