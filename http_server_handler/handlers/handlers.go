package handlers

import (
	"context"
	"github.com/aeralia/http_server/http_server_handler"
)

type Handlers[Req any, Res any] []http_server_handler.Handler[Req, Res]

func (this Handlers[Req, Res]) Handle(ctx context.Context, req Req, res Res) (Res, error) {

	var err error
	for _, handler := range this {
		res, err = handler(ctx, req, res)
		if err != nil {
			return res, err
		}
	}

	return res, nil
}
