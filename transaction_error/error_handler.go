package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/transaction"
)

type ErrorHandler[Req any, Res any] struct {
	transaction.Transaction
	errorHandler []TransactionError
}

func NewErrorHandler[Req any, Res any](
	exchange transaction.Transaction,
	errorHandler []TransactionError,
) *ErrorHandler[Req, Res] {

	return &ErrorHandler[Req, Res]{
		Transaction:  exchange,
		errorHandler: errorHandler,
	}
}

func (receiver ErrorHandler[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	err := receiver.Transaction.Handle(reqHttp, rs)
	if err == nil {
		return nil
	}

	for _, handler := range receiver.errorHandler {

		err = handler.Handle(reqHttp, rs, err)
		if err == nil {
			return nil
		}
	}

	return err

}
