package request

import (
	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
)

type Standard[Data any] struct {
	*Base[Data]
	method string
	path   string

	WrapRequest[Data]
}

func NewStandard[Data any](
	method string,
	path string,
	body function.Factory[Data],
	decoders ...decoder.DecoderT[Data],
) *Standard[Data] {

	result := &Standard[Data]{
		Base: NewBase(body, decoders),
	}

	result.WrapRequest = WrapRequest[Data]{
		ComposeFromTyped: result,
	}
	//result.SetBodyFactory(body)
	//result.SetDecoders(decoders)
	result.SetPath(path)
	result.SetMethod(method)
	return result
}

func (receiver *Standard[Body]) SetMethod(method string) {

	receiver.method = method
}

func (receiver *Standard[Body]) Method() string {

	return receiver.method
}

func (receiver *Standard[Body]) SetPath(path string) {

	receiver.path = path
}

func (receiver *Standard[Body]) Path() string {

	return receiver.path
}
