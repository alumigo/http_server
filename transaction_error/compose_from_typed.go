package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
)

type ComposeFromTyped[Req any, Res any, Err error] struct {
	ComposeError[Req, Res, Err]
}

func (this *ComposeFromTyped[Req, Res, Err]) RequestAny() request.HandlerAny {

	return this.Request()
}

func (this *ComposeFromTyped[Req, Res, Err]) ResponseAny() response.ResponseAny {

	return this.Response()

}

func (this *ComposeFromTyped[Req, Res, Err]) HandleAny(
	req *http.Request,
	res http.ResponseWriter,
	e error,
) (bool, error) {

	assertedReq, ok := e.(Err)
	if ok {
		return this.ComposeError.Handle(req, res, assertedReq)
	}

	return false, e

}
