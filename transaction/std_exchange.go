package transaction

import (
	"net/http"

	"github.com/IBM/fp-go/function"
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type OptTransaction[Req any, Res any] struct {
	Response response.ResponseT[Res]
	Request  request.RequestT[Req]
	Handler  handler.Handler[*handler.Param[Req, Res]]
}

type StdTransaction[Req any, Res any] struct {
	//container.ResponseContainer[response.ResponseT[Res]]
	////request request.RequestT[StdRequest]
	//container3.RequestContainer[request.RequestT[Req]]
	////handler handler.HandlerT[StdRequest, Res]
	//container2.HandlerContainer[*handler.Param[Req, Res]]

	//response response.ResponseT[Res]
	//request  request.RequestT[Req]

	handler ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res, *handler.Param[Req, Res]]

	WrapTransaction[Req, Res]
}

func NewTransactionOpt[Req any, Res any](
	option OptTransaction[Req, Res],
) *StdTransaction[Req, Res] {
	//) *StdTransaction[Req, Res] {

	return NewTransaction(option.Request, option.Response, option.Handler)
}

func NewTransaction[Req any, Res any](
	req request.RequestT[Req],
	res response.ResponseT[Res],
	h handler.Handler[*handler.Param[Req, Res]],

	// ) *StdTransaction[Req, Res] {
) *StdTransaction[Req, Res] {

	result := &StdTransaction[Req, Res]{
		handler: ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res, *handler.Param[Req, Res]]{
			Request:  req,
			Response: res,
			Handler:  h,
		},
	}
	result.WrapTransaction = WrapTransaction[Req, Res]{
		ComposeTransactionT: result,
	}

	//result.Request

	return result

	//return &StdTransaction[Req, Res]{
	//	ResponseContainer: container.NewStdResponseContainer(res),
	//	RequestContainer:  container3.NewStdRequestContainer(req),
	//	HandlerContainer:  container2.NewStdHandlerContainer(handler),
	//}
}

//func NewTransactionAny[Req any, Res any](
//	req request.RequestT[Req],
//	res response.ResponseT[Res],
//	handler handler.Handler[*handler.Param[Req, Res]],
//
//) *Any[Req, Res] {
//
//	return /*NewToAny[Req, Res](*/NewTransaction(req, res, handler)/*)*/
//}

//func (receiver *StdTransaction[Req, Res]) RequestT() request.RequestT[Req] {
//
//	return receiver.handle.Request
//}
//
//func (receiver *StdTransaction[Req, Res]) ResponseT() response.ResponseT[Res] {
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

	return receiver.handler.HandleT(reqHttp, rs, function.Identity[*handler.Param[Req, Res]])
	//
	//reqDefinition := receiver.RequestT()
	////reqHttp := h.RequestT()
	////receiver.HandleT(writer, ErrS{
	////	RequestT: reqDefinition,
	////})
	//
	//data, err := reqDefinition.HandleT(reqHttp)
	//if err != nil {
	//	return err
	//}
	//
	//Response := receiver.ResponseT()
	//
	//encoder, resBody, err := Response.HandleT(reqHttp)
	//if err != nil {
	//	return err
	//}
	//
	//ctx := reqHttp.Context()
	//
	//param := &handler.Param[Req, Res]{
	//	Request:  data,
	//	Response: resBody,
	//	Context:  ctx,
	//}
	////resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
	//err = receiver.Handler(param)
	//if err != nil {
	//	return err
	//}
	//
	//parameter := encoder2.Parameter[Res]{
	//	Request:     reqHttp,
	//	StatusCode:  Response.Status(),
	//	Data:        param.Response,
	//	Context:     param.Context,
	//	Writer:      rs, //h.ResponseT(),
	//	ContentType: encoder.MediaType,
	//}
	//
	//err = encoder.Encoder.EncodeT(parameter)
	//if err != nil {
	//	return err
	//}
	//return nil
}

//type ErrS struct {
//	*http.Request
//	Error error
//}
