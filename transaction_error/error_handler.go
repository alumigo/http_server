package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/transaction"
)

type ErrorHandler[Req any, Res any] struct {
	transaction.Transaction         /*T[Req, TransformerSchema]*/
	errorHandler            []Error /*T[any, any, error]*/
}

func NewErrorHandler[Req any, Res any](
	exchange transaction.Transaction, /*T[Req, TransformerSchema]*/
	errorHandler []Error, /*T[any, any, error]*/
) *ErrorHandler[Req, Res] {

	//sort.SliceStable(errorHandler, func(i, j int) bool {
	//	return errorHandler[i].Priority() > errorHandler[j].Priority()
	//})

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

	//std := &Std[error, TransformerSchema]{
	//	Req:     request.NewStdParam[error]("", "", body.NewStatic(err), receiver.ErrorHandler.DecodersT()),
	//	TransformerSchema:     receiver.ErrorHandler.ResponseT(),
	//	Get: receiver.ErrorHandler.HandleT,
	//}

	//RequestT := receiver.RequestT()
	//method := RequestT.Method()
	//path := RequestT.Path()
	//BodyT := factory.NewStatic(err)

	//handleeWithError := handleable.NewHandleableError(handlee, err)

	for _, handler := range receiver.errorHandler {

		//trx := NewTransaction(
		//	request.NewStdParam[error](method, path, BodyT, handler.DecodersT()),
		//	handler.ResponseT(),
		//	handler.HandleT,
		//)

		err = handler.Handle /*T*/ (reqHttp, rs, err)
		if err == nil {
			return nil
		}
	}

	return err

	//
	//err := receiver.Get.HandleT(writer, req)
	//if err == nil {
	//	return nil
	//}
	//
	//ctx := req.Context()
	//
	//for _, handler := range receiver.ErrorHandler {
	//
	//	reqBody, err := receiver.Get.RequestT().HandleT(req)
	//	if err != nil {
	//
	//		//receiver.ServerResponse.Messages.ResponseErrorHandler(err, writer, r)
	//		panic(err)
	//		return err
	//	}
	//
	//	encoder, resBody, err := receiver.Get.ResponseT().HandleT(req)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//
	//	err = handler.HandleT(ctx, reqBody, resBody)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//
	//	parameter := encoder2.Parameter[TransformerSchema]{
	//		RequestT:    req,
	//		StatusCode: receiver.ResponseT().Status(),
	//		Data:       resBody,
	//		Context:    ctx,
	//		Writer:     writer,
	//	}
	//
	//	err = encoder.EncodeT(parameter)
	//	if err != nil {
	//		panic(err)
	//		return err
	//	}
	//	return nil
	//}

}
