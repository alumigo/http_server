package transaction

import (
	"context"
	"net/http"

	encoder2 "github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/handleable"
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
	Handler  handler.Handler[Req, Res]
}

type StdTransaction[Req any, Res any] struct {
	container.ResponseContainer[response.Response[Res]]
	//request request.Request[StdRequest]
	container3.RequestContainer[request.Request[Req]]
	//handler handler.Handler[StdRequest, Res]
	container2.HandlerContainer[Req, Res]
}

func NewTransactionOpt[Req any, Res any](
	option OptTransaction[Req, Res],
) *StdTransaction[Req, Res] {

	return NewTransaction(option.Request, option.Response, option.Handler)
}

func NewTransaction[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler func(context.Context, Req, Res) (Res, error),

) *StdTransaction[Req, Res] {

	return &StdTransaction[Req, Res]{
		ResponseContainer: container.NewStdResponseContainer(res),
		RequestContainer:  container3.NewStdRequestContainer(req),
		HandlerContainer:  container2.NewStdHandlerContainer(handler),
	}
}

func NewTransactionAny[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler func(context.Context, Req, Res) (Res, error),

) *Any[Req, Res] {

	return NewToAny[Req, Res](NewTransaction(req, res, handler))
}

func (receiver *StdTransaction[Req, Res]) Handle(h handleable.Handleable) error {

	reqDefinition := receiver.RequestContainer.Request()
	reqHttp := h.Request()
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

	resBody, err = receiver.HandlerContainer.Handle(ctx, data, resBody)
	if err != nil {
		return err
	}

	parameter := encoder2.Parameter[Res]{
		Request:     reqHttp,
		StatusCode:  Response.Status(),
		Data:        resBody,
		Context:     ctx,
		Writer:      h.Response(),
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
