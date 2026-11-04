package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/transaction"
)

type TransactionError[Req any, Res any, Err error] interface {
	transaction.Request[Req]
	transaction.Response[Res]
	//ComposeError[Req, Res, Err]
	TransactionErrorAny
	Handle(*http.Request, http.ResponseWriter, Err) (bool, error)
}

type TransactionErrorAny interface {
	transaction.Status
	transaction.RequestAny
	transaction.ResponseAny
	//RequestAny() request.HandlerAny
	//ResponseAny() response.ResponseAny
	HandleError(*http.Request, http.ResponseWriter, error) (bool, error)
}

//type ComposeError[Req any, Res any, Err error] interface {
//	//Request() request.Handler[Req]
//	//Response() response.Response[Res]
//}
