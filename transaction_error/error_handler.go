package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/transaction"
)

type WrapTransaction[Req any, Res any] struct {
	transaction.TransactionAny
	errorHandler []TransactionError
}

func NewWrapTransaction[Req any, Res any](
	exchange transaction.TransactionAny,
	errorHandler []TransactionError,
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

		err = handler.Handle(reqHttp, rs, err)
		if err == nil {
			return nil
		}
	}

	return err

}
