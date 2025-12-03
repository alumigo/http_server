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

func (receiver *StdHandlerContainer[Req]) SetHandler(req handler.Handler[Req]) {
	receiver.Value = req
}

func (receiver *StdHandlerContainer[Req]) Handler() handler.Handler[Req] {
	return receiver.Value
}

func (receiver *StdHandlerContainer[Req]) Handle(req Req) error {
	if receiver.Value == nil {
		return nil
	}
	return receiver.Value(req)
}
