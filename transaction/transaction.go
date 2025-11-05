package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/handleable"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type Transaction[Req any, Res any] interface {
	Request() request.Request[Req]
	Response() response.Response[Res]
	Handle(handleable.Handleable) error
}

type ExpectedErrors /*[StdRequest any, Res any]*/ interface {
	Errors() []error
}

type Base interface {
	Request() request.Base
	Response() response.Status
	Handle(http.ResponseWriter, *http.Request) error
}

//type MutatorRequestTransaction[StdRequest error, Res any] interface {
//	MutatorRequest[StdRequest]
//	Transaction[StdRequest, Res]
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
