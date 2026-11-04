package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/errors"
	"github.com/alumigo/http_server/transaction"
)

type WrapTransaction[Req any, Res any] struct {
	transaction.TransactionAny
	errorHandler []TransactionErrorAny
}

func NewWrapTransaction[Req any, Res any](
	exchange transaction.TransactionAny,
	errorHandler []TransactionErrorAny,
) *WrapTransaction[Req, Res] {

	return &WrapTransaction[Req, Res]{
		TransactionAny: exchange,
		errorHandler:   errorHandler,
	}
}

func (this *WrapTransaction[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	err := this.TransactionAny.Handle(reqHttp, rs)
	if err == nil {
		return nil
	}

	for _, handler := range this.errorHandler {

		ok, handlerErr := handler.HandleError(reqHttp, rs, err)
		if handlerErr != nil {
			return errors.NewHandler(handlerErr, err)
		}
		if ok {
			return nil
		}
	}

	return errors.NewUnhandled(err)

}
