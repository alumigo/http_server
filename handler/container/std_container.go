package container

import (
	"github.com/aeralia/http_server/handler"
)

type StdHandlerContainer[Req any] struct {
	Value handler.Handler[Req]
}

func NewStdHandlerContainer[Req any](
	Handler handler.Handler[Req],
) *StdHandlerContainer[Req] {
	return &StdHandlerContainer[Req]{
		Value: Handler,
	}
}

func (receiver *StdHandlerContainer[Req]) SetHandlerT(req handler.Handler[Req]) {
	receiver.Value = req
}

func (receiver *StdHandlerContainer[Req]) HandlerT() handler.Handler[Req] {
	return receiver.Value
}

func (receiver *StdHandlerContainer[Req]) HandleT(req Req) error {
	if receiver.Value == nil {
		return nil
	}
	return receiver.Value(req)
}
