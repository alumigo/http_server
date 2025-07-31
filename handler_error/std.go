package handler_error

import (
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/response"
)

type Std[Res any] struct {
	handler  handler.Handler[error, Res]
	response response.Response[Res]
}

func NewStd[Res any](
	handler handler.Handler[error, Res],
	response response.Response[Res],
) *Std[Res] {

	return &Std[Res]{
		handler:  handler,
		response: response,
	}
}

func (this *Std[Res]) Handler() handler.Handler[error, Res] {

	return this.handler
}
func (this *Std[Res]) Response() response.Response[Res] {

	return this.response
}
