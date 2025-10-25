package transaction

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type Any[Req any, Res any] struct {
	Exchange[Req, Res]
}

func NewToAny[Req any, Res any](subject Exchange[Req, Res]) *Any[Req, Res] {
	return &Any[Req, Res]{
		Exchange: subject,
	}
}

func (receiver *Any[Req, Res]) Request() request.Request[any] {

	return request.NewAny[Req](receiver.Exchange.Request())
}

func (receiver *Any[Req, Res]) Response() response.Response[any] {

	return response.NewAny[Res](receiver.Exchange.Response())
}

func (receiver *Any[Req, Res]) Unwrap() any {

	return response.NewAny[Res](receiver.Exchange.Response())
}
