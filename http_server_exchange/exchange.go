package http_server_exchange

import (
	"github.com/aeralia/http_server/http_server_exchange/handleable"
	"github.com/aeralia/http_server/http_server_request"
	"github.com/aeralia/http_server/http_server_response"
	"net/http"
)

type Exchange[Req any, Res any] interface {
	Request() http_server_request.Request[Req]
	Response() http_server_response.Response[Res]
	Handle(handleable.Handleable) error
}

type ExpectedErrors /*[Req any, Res any]*/ interface {
	Errors() []error
}

type Base interface {
	Request() http_server_request.Base
	Response() http_server_response.Status
	Handle(http.ResponseWriter, *http.Request) error
}

//type MutatorRequestTransaction[Req error, Res any] interface {
//	MutatorRequest[Req]
//	Exchange[Req, Res]
//}

type MutatorRequest[Req any] interface {
	SetRequest(request2 http_server_request.Request[Req])
}

type Error[Req error] interface {
	MutatorRequest[Req]
	Request() http_server_request.Request[Req]
	Response() http_server_response.Status
	Handle(http.ResponseWriter, *http.Request) error
}
