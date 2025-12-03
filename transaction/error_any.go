package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type ErrorAny[Req any, Res any, Err error] struct {
	Error[Req, Res, Err]
}

func NewErrorAny[Req any, Res any, Err error](exchange Error[Req, Res, Err]) *ErrorAny[Req, Res, Err] {
	return &ErrorAny[Req, Res, Err]{
		Error: exchange,
	}
}

func (receiver *ErrorAny[Req, Res, Err]) Unwrap() any {

	return receiver.Error
}

//func (receiver *ErrorAny[Req, Res]) Decoders() []decoder.Decoder[error] {
//
//	return decoders.ToErrors(receiver.ErrorExchange.Decoders())
//}

func (receiver *ErrorAny[Req, Res, Err]) Response() response.Response[any] {

	return response.NewAny(receiver.Error.Response())
}

func (receiver *ErrorAny[Req, Res, Err]) Request() request.Handler[any] {

	return request.NewAnyHandler(receiver.Error.Request())
}

func (receiver *ErrorAny[Req, Res, Err]) Handle(req *http.Request, res http.ResponseWriter, e error) error {

	if assertedReq, ok := e.(Err); ok {
		return receiver.Error.Handle(req, res, assertedReq)
	}

	return e

}
