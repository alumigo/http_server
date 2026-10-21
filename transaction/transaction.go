package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type Transaction[Req any, Res any] interface {
	TransactionAny

	ComposeTransaction[Req, Res]
	ComposeHandle
}

type TransactionAny interface {
	ComposeTransactionAny
	ComposeHandle
}

type ComposeTransaction[Req any, Res any] interface {
	Request() request.Request[Req]
	Response() response.Response[Res]
}

type ComposeTransactionAny interface {
	RequestAny() request.RequestAny
	ResponseAny() response.ResponseAny
}

type ComposeHandle interface {
	Handle(*http.Request, http.ResponseWriter) error
}

type MutatorRequest[Req any] interface {
	SetRequest(request.Request[Req])
}
