package transaction

import (
	"net/http"

	encoder2 "github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/handler"
	container2 "github.com/aeralia/http_server/handler/container"
	"github.com/aeralia/http_server/request"
	container3 "github.com/aeralia/http_server/request/container"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/response/container"
)

type StdBase[Req any, Res any, ReqObject request.Handler[Req]] struct {
	container.ResponseContainer[response.Response[Res]]
	//request request.Request[StdRequest]
	container3.RequestContainer[ReqObject]
	//handler handler.Handler[StdRequest, Res]
	container2.HandlerContainer[*handler.Param[Req, Res]]
}

func NewBase[Req any, Res any, ReqObject request.Handler[Req]](
	req ReqObject,
	res response.Response[Res],
	handler handler.Handler[*handler.Param[Req, Res]],

) *StdBase[Req, Res, ReqObject] {

	return &StdBase[Req, Res, ReqObject]{
		ResponseContainer: container.NewStdResponseContainer(res),
		RequestContainer:  container3.NewStdRequestContainer(req),
		HandlerContainer:  container2.NewStdHandlerContainer(handler),
	}
}

func (receiver *StdBase[Req, Res, ReqObject]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	reqDefinition := receiver.RequestContainer.Request()
	//reqHttp := h.Request()
	//receiver.Handle(writer, ErrS{
	//	Request: reqDefinition,
	//})

	data, err := reqDefinition.Handle(reqHttp)
	if err != nil {
		return err
	}

	Response := receiver.Response()

	encoder, resBody, err := Response.Handle(reqHttp)
	if err != nil {
		return err
	}

	ctx := reqHttp.Context()

	param := &handler.Param[Req, Res]{
		Request:  data,
		Response: resBody,
		Context:  ctx,
	}
	//resBody, err = receiver.HandlerContainer.Handle(ctx, data, resBody)
	err = receiver.HandlerContainer.Handle(param)
	if err != nil {
		return err
	}

	parameter := encoder2.Parameter[Res]{
		Request:     reqHttp,
		StatusCode:  Response.Status(),
		Data:        param.Response,
		Context:     param.Context,
		Writer:      rs,
		ContentType: encoder.MediaType,
	}

	err = encoder.Encoder.Encode(parameter)
	if err != nil {
		return err
	}
	return nil
}
