package exchange

import (
	"github.com/aeralia/http_server/exchange/handleable"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"net/http"
)

type Exchange[Req any, Res any] interface {
	Request() request.Request[Req]
	Response() response.Response[Res]
	Handle(handleable.Handleable) error
}

type ExpectedErrors /*[Req any, Res any]*/ interface {
	Errors() []error
}

type Base interface {
	Request() request.Base
	Response() response.Status
	Handle(http.ResponseWriter, *http.Request) error
}

//type MutatorRequestTransaction[Req error, Res any] interface {
//	MutatorRequest[Req]
//	Exchange[Req, Res]
//}

type MutatorRequest[Req any] interface {
	SetRequest(request2 request.Request[Req])
}

type Error[Req error] interface {
	MutatorRequest[Req]
	Request() request.Request[Req]
	Response() response.Status
	Handle(http.ResponseWriter, *http.Request) error
}
