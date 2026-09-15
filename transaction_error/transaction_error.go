package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type TransactionErrorT[Req any, Res any, Err error] interface {
	ComposeErrorT[Req, Res, Err]
	TransactionError
}

type TransactionError interface {
	Request() request.Handler
	Response() response.Response
	Handle(*http.Request, http.ResponseWriter, error) error
}

type ComposeErrorT[Req any, Res any, Err error] interface {
	RequestT() request.HandlerT[Req]
	ResponseT() response.ResponseT[Res]
	HandleT(*http.Request, http.ResponseWriter, Err) error
}
