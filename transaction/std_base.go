package transaction

//
//import (
//	"net/http"
//
//	encoder2 "github.com/aeralia/http_server/encoder"
//	"github.com/aeralia/http_server/handler"
//	container2 "github.com/aeralia/http_server/handler/container"
//	"github.com/aeralia/http_server/request"
//	container3 "github.com/aeralia/http_server/request/container"
//	"github.com/aeralia/http_server/response"
//	"github.com/aeralia/http_server/response/container"
//)
//
//type StdBase[Req any, Res any, ReqObject request.HandlerT[Req]] struct {
//	container.ResponseContainer[response.ResponseT[Res]]
//	//request request.RequestT[StdRequest]
//	container3.RequestContainer[ReqObject]
//	//handler handler.HandlerT[StdRequest, Res]
//	container2.HandlerContainer[*handler.Param[Req, Res]]
//
//	//WrapTransaction[Req, Res]
//}
//
//func NewBase[Req any, Res any, ReqObject request.HandlerT[Req]](
//	req ReqObject,
//	res response.ResponseT[Res],
//	handler handler.Handler[*handler.Param[Req, Res]],
//
//) *StdBase[Req, Res, ReqObject] {
//
//	result := &StdBase[Req, Res, ReqObject]{
//		ResponseContainer: container.NewStdResponseContainer(res),
//		RequestContainer:  container3.NewStdRequestContainer(req),
//		HandlerContainer:  container2.NewStdHandlerContainer(handler),
//	}
//
//	//result.WrapTransaction = WrapTransaction[Req, Res]{
//	//	ComposeTransactionT: result,
//	//}
//
//	return result
//}
//
//func (receiver *StdBase[Req, Res, ReqObject]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {
//
//	reqDefinition := receiver.RequestContainer.RequestT()
//	//reqHttp := h.RequestT()
//	//receiver.HandleT(writer, ErrS{
//	//	RequestT: reqDefinition,
//	//})
//
//	data, err := reqDefinition.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	Response := receiver.ResponseT()
//
//	encoder, resBody, err := Response.HandleT(reqHttp)
//	if err != nil {
//		return err
//	}
//
//	ctx := reqHttp.Context()
//
//	param := &handler.Param[Req, Res]{
//		Request:  data,
//		Response: resBody,
//		Context:  ctx,
//	}
//	//resBody, err = receiver.HandlerContainer.HandleT(ctx, data, resBody)
//	err = receiver.HandlerContainer.HandleT(param)
//	if err != nil {
//		return err
//	}
//
//	parameter := encoder2.Parameter[Res]{
//		Request:     reqHttp,
//		StatusCode:  Response.Status(),
//		Data:        param.Response,
//		Context:     param.Context,
//		Writer:      rs,
//		ContentType: encoder.MediaType,
//	}
//
//	err = encoder.Encoder.EncodeT(parameter)
//	if err != nil {
//		return err
//	}
//	return nil
//}
