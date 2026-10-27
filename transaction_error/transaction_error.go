package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type TransactionErrorAny interface {
	RequestAny() request.HandlerAny
	ResponseAny() response.ResponseAny
	HandleAny(*http.Request, http.ResponseWriter, error) (bool, error)
}

type TransactionError[Req any, Res any, Err error] interface {
	ComposeError[Req, Res, Err]
	TransactionErrorAny
}

type ComposeError[Req any, Res any, Err error] interface {
	Request() request.Handler[Req]
	Response() response.Response[Res]
	Handle(*http.Request, http.ResponseWriter, Err) (bool, error)
}
