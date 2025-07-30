package handler_error

import (
	"github.com/aeralia/http_server/http_server_handler"
	"github.com/aeralia/http_server/http_server_response"
)

type Std[Res any] struct {
	handler  http_server_handler.Handler[error, Res]
	response http_server_response.Response[Res]
}

func NewStd[Res any](
	handler http_server_handler.Handler[error, Res],
	response http_server_response.Response[Res],
) *Std[Res] {

	return &Std[Res]{
		handler:  handler,
		response: response,
	}
}

func (this *Std[Res]) Handler() http_server_handler.Handler[error, Res] {

	return this.handler
}
func (this *Std[Res]) Response() http_server_response.Response[Res] {

	return this.response
}
