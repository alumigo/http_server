package transaction_error

//
//import (
//	"github.com/aeralia/http_server/handleable"
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//)
//
////type ErrorExchange[StdRequest error, Res any] interface {
////	Decoders() []decoder.Decoder[StdRequest]
////	Response() response.Response[Res]
////	Handle(context.Context, StdRequest, Res) (Res, error)
////}
//
//type ErrorExchange[Req error, Res any /*, Err error*/] interface {
//	Request() request.RequestError[Req]
//	Response() response.Response[Res]
//	Handle(handleable.HandleableErrorGetter[Req]) error
//	//Handle(Err, http.ResponseWriter, *http.Request) error
//	Priority() int
//}
