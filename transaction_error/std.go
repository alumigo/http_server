package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction_error/handler"
)

type TransactionErrorOpt[Req any, Res any, Err error] struct {
	Response response.ResponseT[Res]
	Request  request.HandlerT[Req]
	//Handler  handler.Handler[*handler.ParamError[T, TransformerSchema, Err]]
}

type StdError[Req any, Res any, Err error] struct {
	//container.ResponseContainer[response.ResponseT[TransformerSchema]]
	////request request.RequestT[StdRequest]
	//container3.RequestContainer[request.HandlerT[T]]
	////handler handler.HandlerT[StdRequest, TransformerSchema]
	//container2.HandlerContainer[*handler.ParamError[T, TransformerSchema, Err]]

	handler transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res /*, *handler.ParamError[T, TransformerSchema, Err]*/]
	Handler handler.Handler[Req, Res, Err]
	//Option TransactionErrorOpt[T, TransformerSchema, Err]

	WrapTransactionError[Req, Res, Err]
}

func NewError[Req any, Res any, Err error](
	req request.HandlerT[Req],
	res response.ResponseT[Res],
	Handler handler.Handler[Req, Res, Err],
	// ) *StdError[T, TransformerSchema] {
) *StdError[Req, Res, Err] {

	result := &StdError[Req, Res, Err]{
		//ResponseContainer: container.NewStdResponseContainer(res),
		//RequestContainer:  container3.NewStdRequestContainer(req),
		//HandlerContainer:  container2.NewStdHandlerContainer(handler),
		//
		handler: transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res /*, *handler.ParamError[T, TransformerSchema, Err]*/]{
			Request:  req,
			Response: res,
		},
		Handler: Handler,
		//Option: TransactionErrorOpt[T, TransformerSchema, Err]{
		//	Response: res,
		//	Request:  req,
		//	Handler:  Handler,
		//},
	}

	result.WrapTransactionError = WrapTransactionError[Req, Res, Err]{
		ComposeErrorT: result,
	}

	return result
}

func (receiver *StdError[Req, Res, Err]) RequestT() request.HandlerT[Req] {
	return receiver.handler.Request
}

func (receiver *StdError[Req, Res, Err]) ResponseT() response.ResponseT[Res] {
	return receiver.handler.Response
}

func (receiver *StdError[Req, Res, Err]) HandleT(req *http.Request, res http.ResponseWriter, Er Err) error {

	result, err := receiver.handler.PreHandle(req)
	if err != nil {
		return err
	}

	param := &handler.Param[Req, Res, Err]{
		Param: result.Param,
		Error: Er,
	}
	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)

	err = receiver.Handler(param)
	//if receiver.Handler != nil {
	//err = receiver.Handler(callResult)
	if err != nil {
		return err
	}
	//}

	return receiver.handler.PostHandle(req, res, result)
	//
	//data, err := receiver.Option.Request.HandleT(req)
	//if err != nil {
	//	return err
	//}
	//
	//encoder, resBody, err := receiver.Option.Response.HandleT(req)
	//if err != nil {
	//	return err
	//}
	//
	//ctx := req.Context()
	//
	//param := &handler.ParamError[T, TransformerSchema, Err]{
	//	Param: handler.Param[T, TransformerSchema]{
	//		Request:  data,
	//		Response: resBody,
	//		Context:  ctx,
	//	},
	//	Error: Er,
	//}
	//
	////resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
	//
	////callResult := paramFn(param)
	////if receiver.Handler != nil {
	//err = receiver.Option.Handler(param)
	//if err != nil {
	//	return err
	//}
	////}
	//
	//parameter := encoder2.Parameter[TransformerSchema]{
	//	Request:     req,
	//	StatusCode:  receiver.Option.Response.Status(),
	//	Data:        param.Response,
	//	Context:     param.Context,
	//	Writer:      res,
	//	ContentType: encoder.MediaType,
	//}
	//
	//if parameter.StatusCode > 0 {
	//	res.WriteHeader(parameter.StatusCode)
	//}
	//
	//for _, value := range encoder.TransformerEncoder {
	//	err = value.EncodeT(parameter)
	//	if err != nil {
	//		return err
	//	}
	//}
	//return nil

	//return receiver.handler.HandleT(req, res, func(h *handler.Param[T, TransformerSchema]) *handler.ParamError[T, TransformerSchema, Err] {
	//	return &handler.ParamError[T, TransformerSchema, Err]{
	//		Param: *h,
	//		Error: err,
	//	}
	//})

	//base := transaction.NewBase(receiver.RequestT(), receiver.ResponseT(), func(p *handler.Param[T, TransformerSchema]) error {
	//
	//	e := receiver.HandlerContainer.HandleT(&handler.ParamError[T, TransformerSchema, Err]{
	//		Param: *p,
	//		Error: err,
	//	})
	//
	//	return e
	//
	//})
	//
	//return base.Handle(req, res)

}

//func (receiver *StdError[T, TransformerSchema, Err]) HandleT(req *http.Request, res http.ResponseWriter, Er Err) error {
//
//	data, err := receiver.Option.Request.HandleT(req)
//	if err != nil {
//		return err
//	}
//
//	encoder, resBody, err := receiver.Option.Response.HandleT(req)
//	if err != nil {
//		return err
//	}
//
//	ctx := req.Context()
//
//	param := &handler.ParamError[T, TransformerSchema, Err]{
//		Param: handler.Param[T, TransformerSchema]{
//			Request:  data,
//			Response: resBody,
//			Context:  ctx,
//		},
//		Error: Er,
//	}
//
//	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
//
//	//callResult := paramFn(param)
//	//if receiver.Handler != nil {
//	err = receiver.Option.Handler(param)
//	if err != nil {
//		return err
//	}
//	//}
//
//	parameter := encoder2.Parameter[TransformerSchema]{
//		Request:     req,
//		StatusCode:  receiver.Option.Response.Status(),
//		Data:        param.Response,
//		Context:     param.Context,
//		Writer:      res,
//		ContentType: encoder.MediaType,
//	}
//
//	if parameter.StatusCode > 0 {
//		res.WriteHeader(parameter.StatusCode)
//	}
//
//	for _, value := range encoder.TransformerEncoder {
//		err = value.EncodeT(parameter)
//		if err != nil {
//			return err
//		}
//	}
//	return nil
//
//	//return receiver.handler.HandleT(req, res, func(h *handler.Param[T, TransformerSchema]) *handler.ParamError[T, TransformerSchema, Err] {
//	//	return &handler.ParamError[T, TransformerSchema, Err]{
//	//		Param: *h,
//	//		Error: err,
//	//	}
//	//})
//
//	//base := transaction.NewBase(receiver.RequestT(), receiver.ResponseT(), func(p *handler.Param[T, TransformerSchema]) error {
//	//
//	//	e := receiver.HandlerContainer.HandleT(&handler.ParamError[T, TransformerSchema, Err]{
//	//		Param: *p,
//	//		Error: err,
//	//	})
//	//
//	//	return e
//	//
//	//})
//	//
//	//return base.Handle(req, res)
//
//}
