package container

import (
	"context"
	"github.com/aeralia/http_server/handler"
)

type StdHandlerContainer[Req any, Res any] struct {
	Value handler.Handler[Req, Res]
}

func NewStdHandlerContainer[Req any, Res any](
	Handler handler.Handler[Req, Res],
) *StdHandlerContainer[Req, Res] {
	return &StdHandlerContainer[Req, Res]{
		Value: Handler,
	}
}

func (receiver *StdHandlerContainer[Req, Res]) SetHandler(req handler.Handler[Req, Res]) {
	receiver.Value = req
}

func (receiver *StdHandlerContainer[Req, Res]) Handler() handler.Handler[Req, Res] {
	return receiver.Value
}

func (receiver *StdHandlerContainer[Req, Res]) Handle(ctx context.Context, req Req, res Res) (Res, error) {
	return receiver.Value(ctx, req, res)
}
