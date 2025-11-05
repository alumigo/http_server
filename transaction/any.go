package transaction

import (
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type Any[Req any, Res any] struct {
	Transaction[Req, Res]
}

func NewToAny[Req any, Res any](subject Transaction[Req, Res]) *Any[Req, Res] {
	return &Any[Req, Res]{
		Transaction: subject,
	}
}

func (receiver *Any[Req, Res]) Request() request.Request[any] {

	return request.NewAny[Req](receiver.Transaction.Request())
}

func (receiver *Any[Req, Res]) Response() response.Response[any] {

	return response.NewAny[Res](receiver.Transaction.Response())
}

func (receiver *Any[Req, Res]) Unwrap() any {

	return response.NewAny[Res](receiver.Transaction.Response())
}
