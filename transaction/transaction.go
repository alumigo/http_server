package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type Transaction[Req any, Res any] interface {
	Request() request.Request[Req]
	Response() response.Response[Res]
	Handle(*http.Request, http.ResponseWriter) error
}

type Error[Req any, Res any, Err error] interface {
	//MutatorRequest[Req]
	Request() request.Handler[Req]
	Response() response.Response[Res]
	Handle(*http.Request, http.ResponseWriter, Err) error
}

type Base interface {
	Request() request.Base
	Response() response.Status
	Handle(*http.Request, http.ResponseWriter) error
}

//type MutatorRequestTransaction[StdRequest error, Res any] interface {
//	MutatorRequest[StdRequest]
//	Transaction[StdRequest, Res]
//}

type MutatorRequest[Req any] interface {
	SetRequest(request2 request.Request[Req])
}
