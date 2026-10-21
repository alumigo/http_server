package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type TransactionError interface {
	Request() request.HandlerAny
	Response() response.ResponseAny
	Handle(*http.Request, http.ResponseWriter, error) error
}

type TransactionErrorT[Req any, Res any, Err error] interface {
	ComposeErrorT[Req, Res, Err]
	TransactionError
}

type ComposeErrorT[Req any, Res any, Err error] interface {
	RequestT() request.Handler[Req]
	ResponseT() response.Response[Res]
	HandleT(*http.Request, http.ResponseWriter, Err) error
}
