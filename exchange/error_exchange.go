package exchange

import (
	"github.com/aeralia/http_server/exchange/handleable"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

//type ErrorExchange[Req error, Res any] interface {
//	Decoders() []decoder.Decoder[Req]
//	Response() response.Response[Res]
//	Handle(context.Context, Req, Res) (Res, error)
//}

type ErrorExchange[Req error, Res any] interface {
	Request() request.RequestError[Req]
	Response() response.Response[Res]
	Handle(handleable.HandleableErrorGetter[Req]) error
	Priority() int
}
