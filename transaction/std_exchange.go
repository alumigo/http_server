package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction/handler"
)

type TransactionOpt[Req any, Res any] struct {
	Response response.ResponseT[Res]
	Request  request.RequestT[Req]
	Handler  handler.Handler[Req, Res]
}

type StdTransaction[Req any, Res any] struct {
	//container.ResponseContainer[response.ResponseT[TransformerSchema]]
	////request request.RequestT[StdRequest]
	//container3.RequestContainer[request.RequestT[T]]
	////handler handler.HandlerT[StdRequest, TransformerSchema]
	//container2.HandlerContainer[*handler.Param[T, TransformerSchema]]

	//response response.ResponseT[TransformerSchema]
	//request  request.RequestT[T]

	handler ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res /*, *handler.Param[T, TransformerSchema]*/]
	Handler handler.Handler[Req, Res]
	//Option TransactionOpt[T, TransformerSchema]
	WrapTransaction[Req, Res]
}

func NewTransactionOpt[Req any, Res any](
	option TransactionOpt[Req, Res],
) *StdTransaction[Req, Res] {
	//) *StdTransaction[T, TransformerSchema] {

	return NewTransaction(option.Request, option.Response, option.Handler)
}

func NewTransaction[Req any, Res any](
	req request.RequestT[Req],
	res response.ResponseT[Res],
	h handler.Handler[Req, Res],

) *StdTransaction[Req, Res] {

	result := &StdTransaction[Req, Res]{
		Handler: h,
		handler: ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res /*, *handler.Param[T, TransformerSchema]*/]{
			Request:  req,
			Response: res,
		},
	}
	result.WrapTransaction = WrapTransaction[Req, Res]{
		ComposeTransactionT: result,
	}

	//result.Request

	return result

	//return &StdTransaction[T, TransformerSchema]{
	//	ResponseContainer: container.NewStdResponseContainer(res),
	//	RequestContainer:  container3.NewStdRequestContainer(req),
	//	HandlerContainer:  container2.NewStdHandlerContainer(handler),
	//}
}

//func NewTransactionAny[T any, TransformerSchema any](
//	req request.RequestT[T],
//	res response.ResponseT[TransformerSchema],
//	handler handler.Handler[*handler.Param[T, TransformerSchema]],
//
//) *Any[T, TransformerSchema] {
//
//	return /*NewToAny[T, TransformerSchema](*/NewTransaction(req, res, handler)/*)*/
//}

//func (receiver *StdTransaction[T, TransformerSchema]) RequestT() request.RequestT[T] {
//
//	return receiver.handle.Request
//}
//
//func (receiver *StdTransaction[T, TransformerSchema]) ResponseT() response.ResponseT[TransformerSchema] {
//
//	return receiver.handle.Response
//}

func (receiver *StdTransaction[Req, Res]) RequestT() request.RequestT[Req] {

	return receiver.handler.Request
}

func (receiver *StdTransaction[Req, Res]) ResponseT() response.ResponseT[Res] {

	return receiver.handler.Response
}

func (receiver *StdTransaction[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	result, err := receiver.handler.PreHandle(reqHttp)
	if err != nil {
		return err
	}

	param := &result.Param
	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)

	err = receiver.Handler(param)
	//if receiver.Handler != nil {
	//err = receiver.Handler(callResult)
	if err != nil {
		return err
	}
	//}

	return receiver.handler.PostHandle(reqHttp, rs, result)
	//
	//parameter := encoder2.Parameter[TransformerSchema]{
	//	Request:     reqHttp,
	//	StatusCode:  receiver.Option.Response.Status(),
	//	Data:        param.Response,
	//	Context:     param.Context,
	//	Writer:      rs,
	//	ContentType: encoder.MediaType,
	//}
	//
	//if parameter.StatusCode > 0 {
	//	rs.WriteHeader(parameter.StatusCode)
	//}
	//
	//for _, value := range encoder.TransformerEncoder {
	//	err = value.EncodeT(parameter)
	//	if err != nil {
	//		return err
	//	}
	//}
	//return nil

	//return receiver.handler.HandleT(reqHttp, rs, function.Identity[*handler.Param[T, TransformerSchema]])

}

//
//func (receiver *StdTransaction[T, TransformerSchema]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {
//
//	data, err := receiver.handler.Request.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	encoder, resBody, err := receiver.handler.Response.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	ctx := reqHttp.Context()
//
//	param := &handler.Param[T, TransformerSchema]{
//		Request:  data,
//		Response: resBody,
//		Context:  ctx,
//	}
//	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
//
//	err = receiver.Option.Handler(param)
//	//if receiver.Handler != nil {
//	//err = receiver.Handler(callResult)
//	if err != nil {
//		return err
//	}
//	//}
//
//	parameter := encoder2.Parameter[TransformerSchema]{
//		Request:     reqHttp,
//		StatusCode:  receiver.Option.Response.Status(),
//		Data:        param.Response,
//		Context:     param.Context,
//		Writer:      rs,
//		ContentType: encoder.MediaType,
//	}
//
//	if parameter.StatusCode > 0 {
//		rs.WriteHeader(parameter.StatusCode)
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
//	//return receiver.handler.HandleT(reqHttp, rs, function.Identity[*handler.Param[T, TransformerSchema]])
//
//}

//type ErrS struct {
//	*http.Request
//	Error error
//}
