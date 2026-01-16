package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type TransactionT[Req any, Res any] interface {
	Transaction

	ComposeTransactionT[Req, Res]
	ComposeHandle
}

type Transaction interface {
	ComposeTransaction
	ComposeHandle
}

type ComposeTransactionT[Req any, Res any] interface {
	RequestT() request.RequestT[Req]
	ResponseT() response.ResponseT[Res]
}

type ComposeTransaction interface {
	Request() request.Request
	Response() response.Response
}

type ComposeHandle interface {
	Handle(*http.Request, http.ResponseWriter) error
}

//type ComposeTransaction interface {
//	RequestT() request.RequestT[any]
//	ResponseT() response.ResponseT[any]
//	Handle(*http.RequestT, http.ResponseWriter) error
//}

type MutatorRequest[Req any] interface {
	SetRequest(request2 request.RequestT[Req])
}
