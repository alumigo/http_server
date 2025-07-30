package http_server_exchange

import (
	"github.com/aeralia/http_server/http_server_exchange/handleable"
	"github.com/aeralia/http_server/http_server_request"
	"github.com/aeralia/http_server/http_server_response"
)

//type ErrorExchange[Req error, Res any] interface {
//	Decoders() []decoder.Decoder[Req]
//	Response() response.Response[Res]
//	Handle(context.Context, Req, Res) (Res, error)
//}

type ErrorExchange[Req error, Res any] interface {
	Request() http_server_request.RequestError[Req]
	Response() http_server_response.Response[Res]
	Handle(handleable.HandleableErrorGetter[Req]) error
	Priority() int
}
