package transaction

import (
	"github.com/aeralia/http_server/handleable"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

//type ErrorExchange[StdRequest error, Res any] interface {
//	Decoders() []decoder.Decoder[StdRequest]
//	Response() response.Response[Res]
//	Handle(context.Context, StdRequest, Res) (Res, error)
//}

type ErrorExchange[Req error, Res any] interface {
	Request() request.RequestError[Req]
	Response() response.Response[Res]
	Handle(handleable.HandleableErrorGetter[Req]) error
	Priority() int
}
