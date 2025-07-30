package http_server_exchange

import (
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_server/http_server_exchange/handleable"
	"github.com/aeralia/http_server/http_server_response"
)

type ErrorAny[Req error, Res any] struct {
	ErrorExchange[Req, Res]
}

func NewErrorAny[Req error, Res any](exchange ErrorExchange[Req, Res]) *ErrorAny[Req, Res] {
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

func (receiver *ErrorAny[Req, Res]) Response() http_server_response.Response[any] {

	return http_server_response.NewAny(receiver.ErrorExchange.Response())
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
