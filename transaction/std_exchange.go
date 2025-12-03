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

type OptTransaction[Req any, Res any] struct {
	Response response.Response[Res]
	Request  request.Request[Req]
	Handler  handler.Handler[*handler.Param[Req, Res]]
}

type StdTransaction[Req any, Res any] struct {
	container.ResponseContainer[response.Response[Res]]
	//request request.Request[StdRequest]
	container3.RequestContainer[request.Request[Req]]
	//handler handler.Handler[StdRequest, Res]
	container2.HandlerContainer[*handler.Param[Req, Res]]
}

func NewTransactionOpt[Req any, Res any](
	option OptTransaction[Req, Res],
) *StdBase[Req, Res, request.Request[Req]] {
	//) *StdTransaction[Req, Res] {

	return NewTransaction(option.Request, option.Response, option.Handler)
}

func NewTransaction[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler handler.Handler[*handler.Param[Req, Res]],

	// ) *StdTransaction[Req, Res] {
) *StdBase[Req, Res, request.Request[Req]] {

	return NewBase[Req, Res, request.Request[Req]](req, res, handler)

	//return &StdTransaction[Req, Res]{
	//	ResponseContainer: container.NewStdResponseContainer(res),
	//	RequestContainer:  container3.NewStdRequestContainer(req),
	//	HandlerContainer:  container2.NewStdHandlerContainer(handler),
	//}
}

func NewTransactionAny[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler handler.Handler[*handler.Param[Req, Res]],

) *Any[Req, Res] {

	return NewToAny[Req, Res](NewTransaction(req, res, handler))
}

func (receiver *StdTransaction[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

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
		Writer:      rs, //h.Response(),
		ContentType: encoder.MediaType,
	}

	err = encoder.Encoder.Encode(parameter)
	if err != nil {
		return err
	}
	return nil
}

type ErrS struct {
	*http.Request
	Error error
}
