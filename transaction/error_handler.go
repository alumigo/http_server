package transaction

import (
	"sort"

	"github.com/aeralia/http_server/handleable"
	"github.com/aeralia/http_server/transaction_error"
)

type ErrorHandler[Req any, Res any] struct {
	Transaction[Req, Res]
	errorHandler []transaction_error.ErrorExchange[error, any]
}

func NewErrorHandler[Req any, Res any](
	exchange Transaction[Req, Res],
	errorHandler []transaction_error.ErrorExchange[error, any],
) *ErrorHandler[Req, Res] {

	sort.SliceStable(errorHandler, func(i, j int) bool {
		return errorHandler[i].Priority() > errorHandler[j].Priority()
	})

	return &ErrorHandler[Req, Res]{
		Transaction:  exchange,
		errorHandler: errorHandler,
	}
}

func (receiver ErrorHandler[Req, Res]) Handle(handlee handleable.Handleable) error {

	err := receiver.Transaction.Handle(handlee)
	if err == nil {
		return nil
	}

	//std := &Std[error, Res]{
	//	Req:     request.NewStdParam[error]("", "", body.NewStatic(err), receiver.ErrorHandler.Decoders()),
	//	Res:     receiver.ErrorHandler.Response(),
	//	Get: receiver.ErrorHandler.Handle,
	//}

	//Request := receiver.Request()
	//method := Request.Method()
	//path := Request.Path()
	//Body := factory.NewStatic(err)

	handleeWithError := handleable.NewHandleableError(handlee, err)

	for _, handler := range receiver.errorHandler {

		//trx := NewTransaction(
		//	request.NewStdParam[error](method, path, Body, handler.Decoders()),
		//	handler.Response(),
		//	handler.Handle,
		//)

		err = handler.Handle(handleeWithError)
		if err == nil {
			return nil
		}
	}

	return err

	//
	//err := receiver.Get.Handle(writer, req)
	//if err == nil {
	//	return nil
	//}
	//
	//ctx := req.Context()
	//
	//for _, handler := range receiver.ErrorHandler {
	//
	//	reqBody, err := receiver.Get.Request().Handle(req)
	//	if err != nil {
	//
	//		//receiver.ServerResponse.Messages.ResponseErrorHandler(err, writer, r)
	//		panic(err)
	//		return err
	//	}
	//
	//	encoder, resBody, err := receiver.Get.Response().Handle(req)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//
	//	err = handler.Handle(ctx, reqBody, resBody)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//
	//	parameter := encoder2.Parameter[Res]{
	//		Request:    req,
	//		StatusCode: receiver.Response().Status(),
	//		Data:       resBody,
	//		Context:    ctx,
	//		Writer:     writer,
	//	}
	//
	//	err = encoder.Encode(parameter)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//	return nil
	//}

}
