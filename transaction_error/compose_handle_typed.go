package transaction_error

import (
	"net/http"
)

type ComposeFromTyped[Err error] struct {
	TransactionError interface {
		Handle(*http.Request, http.ResponseWriter, Err) (bool, error)
	}
}

//func (this *ComposeFromTyped[Req, Res, Err]) RequestAny() request.HandlerAny {
//
//	return this.Request()
//}
//
//func (this *ComposeFromTyped[Req, Res, Err]) ResponseAny() response.ResponseAny {
//
//	return this.Response()
//
//}

func (this *ComposeFromTyped[Err]) HandleError(
	req *http.Request,
	res http.ResponseWriter,
	e error,
) (bool, error) {

	assertedReq, ok := e.(Err)
	if ok {
		return this.TransactionError.Handle(req, res, assertedReq)
	}

	return false, e

}
