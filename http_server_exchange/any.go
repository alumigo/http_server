package http_server_exchange

import (
	"github.com/aeralia/http_server/http_server_request"
	"github.com/aeralia/http_server/http_server_response"
)

type Any[Req any, Res any] struct {
	Exchange[Req, Res]
}

func NewAny[Req any, Res any](subject Exchange[Req, Res]) *Any[Req, Res] {
	return &Any[Req, Res]{
		Exchange: subject,
	}
}

func (receiver *Any[Req, Res]) Request() http_server_request.Request[any] {

	return http_server_request.NewAny[Req](receiver.Exchange.Request())
}

func (receiver *Any[Req, Res]) Response() http_server_response.Response[any] {

	return http_server_response.NewAny[Res](receiver.Exchange.Response())
}

func (receiver *Any[Req, Res]) Unwrap() any {

	return http_server_response.NewAny[Res](receiver.Exchange.Response())
}
