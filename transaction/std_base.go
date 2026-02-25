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
//type StdBase[Req any, TransformerSchema any, ReqObject request.HandlerT[Req]] struct {
//	container.ResponseContainer[response.ResponseT[TransformerSchema]]
//	//request request.RequestT[StdRequest]
//	container3.RequestContainer[ReqObject]
//	//handler handler.HandlerT[StdRequest, TransformerSchema]
//	container2.HandlerContainer[*handler.Param[Req, TransformerSchema]]
//
//	//WrapTransaction[Req, TransformerSchema]
//}
//
//func NewBase[Req any, TransformerSchema any, ReqObject request.HandlerT[Req]](
//	req ReqObject,
//	res response.ResponseT[TransformerSchema],
//	handler handler.Handler[*handler.Param[Req, TransformerSchema]],
//
//) *StdBase[Req, TransformerSchema, ReqObject] {
//
//	result := &StdBase[Req, TransformerSchema, ReqObject]{
//		ResponseContainer: container.NewStdResponseContainer(res),
//		RequestContainer:  container3.NewStdRequestContainer(req),
//		HandlerContainer:  container2.NewStdHandlerContainer(handler),
//	}
//
//	//result.WrapTransaction = WrapTransaction[Req, TransformerSchema]{
//	//	ComposeTransactionT: result,
//	//}
//
//	return result
//}
//
//func (receiver *StdBase[Req, TransformerSchema, ReqObject]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {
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
//	param := &handler.Param[Req, TransformerSchema]{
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
//	parameter := encoder2.Parameter[TransformerSchema]{
//		Request:     reqHttp,
//		StatusCode:  Response.Status(),
//		Data:        param.Response,
//		Context:     param.Context,
//		Writer:      rs,
//		ContentType: encoder.MediaType,
//	}
//
//	err = encoder.TransformerEncoder.EncodeT(parameter)
//	if err != nil {
//		return err
//	}
//	return nil
//}
