package transaction

import (
	"net/http"
)

type ErrorHandler[Req any, Res any] struct {
	Transaction[Req, Res]
	errorHandler []Error[any, any, error]
}

func NewErrorHandler[Req any, Res any](
	exchange Transaction[Req, Res],
	errorHandler []Error[any, any, error],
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

	//std := &Std[error, Res]{
	//	Req:     request.NewStdParam[error]("", "", body.NewStatic(err), receiver.ErrorHandler.Decoders()),
	//	Res:     receiver.ErrorHandler.Response(),
	//	Get: receiver.ErrorHandler.Handle,
	//}

	//Request := receiver.Request()
	//method := Request.Method()
	//path := Request.Path()
	//Body := factory.NewStatic(err)

	//handleeWithError := handleable.NewHandleableError(handlee, err)

	for _, handler := range receiver.errorHandler {

		//trx := NewTransaction(
		//	request.NewStdParam[error](method, path, Body, handler.Decoders()),
		//	handler.Response(),
		//	handler.Handle,
		//)

		err = handler.Handle(reqHttp, rs, err)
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
