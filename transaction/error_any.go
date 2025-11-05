package transaction

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_server/handleable"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction_error"
)

type ErrorAny[Req error, Res any] struct {
	transaction_error.ErrorExchange[Req, Res]
}

func NewErrorAny[Req error, Res any](exchange transaction_error.ErrorExchange[Req, Res]) *ErrorAny[Req, Res] {
	return &ErrorAny[Req, Res]{
		ErrorExchange: exchange,
	}
}

func (receiver *ErrorAny[Req, Res]) Unwrap() any {

	return receiver.ErrorExchange
}

//func (receiver *ErrorAny[Req, Res]) Decoders() []decoder.Decoder[error] {
//
//	return decoders.ToErrors(receiver.ErrorExchange.Decoders())
//}

func (receiver *ErrorAny[Req, Res]) Response() response.Response[any] {

	return response.NewAny(receiver.ErrorExchange.Response())
}

func (receiver *ErrorAny[Req, Res]) Handle(h handleable.HandleableErrorGetter[error]) error {

	var assertedReq handleable.HandleableErrorGetter[Req]
	//var assertedRes Res
	var ok bool
	//
	if assertedReq, ok = h.(handleable.HandleableErrorGetter[Req]); !ok {
		return errors.NewTypeFromValue(*new(Req), h.Request(), nil)
	}
	//
	//if assertedRes, ok = res.(Res); !ok {
	//	return nil, err.NewType(*new(Req), req)
	//}

	return receiver.ErrorExchange.Handle(assertedReq)
}
