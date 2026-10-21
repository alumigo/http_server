package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type ComposeFromTyped[Req any, Res any, Err error] struct {
	ComposeErrorT[Req, Res, Err]
}

func (this *ComposeFromTyped[Req, Res, Err]) Request() request.HandlerAny {

	return this.RequestT()
}

func (this *ComposeFromTyped[Req, Res, Err]) Response() response.ResponseAny {

	return this.ResponseT()

}

func (this *ComposeFromTyped[Req, Res, Err]) Handle(
	req *http.Request,
	res http.ResponseWriter,
	e error,
) error {

	assertedReq, ok := e.(Err)
	if ok {
		return this.ComposeErrorT.HandleT(req, res, assertedReq)
	}

	return e

}
