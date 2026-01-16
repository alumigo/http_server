package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type WrapTransactionError[Req any, Res any, Err error] struct {
	ComposeErrorT[Req, Res, Err]
}

func (this *WrapTransactionError[Req, Res, Err]) Request() request.Handler {

	return this.RequestT()
}

func (this *WrapTransactionError[Req, Res, Err]) Response() response.Response {

	return this.ResponseT()

}

func (this *WrapTransactionError[Req, Res, Err]) Handle(req *http.Request, res http.ResponseWriter, e error) error {

	if assertedReq, ok := e.(Err); ok {
		return this.ComposeErrorT.HandleT(req, res, assertedReq)
	}

	return e

}
