package http_server_exchange

import (
	"context"
	encoder2 "github.com/aeralia/http_server/http_server_encoder"
	"github.com/aeralia/http_server/http_server_exchange/handleable"
	"github.com/aeralia/http_server/http_server_handler"
	container2 "github.com/aeralia/http_server/http_server_handler/container"
	"github.com/aeralia/http_server/http_server_request"
	container3 "github.com/aeralia/http_server/http_server_request/container"
	"github.com/aeralia/http_server/http_server_response"
	"github.com/aeralia/http_server/http_server_response/container"
	"net/http"
)

type StdExchangeOption[Req any, Res any] struct {
	Response http_server_response.Response[Res]
	Request  http_server_request.Request[Req]
	Handler  http_server_handler.Handler[Req, Res]
}

type StdExchange[Req any, Res any] struct {
	container.ResponseContainer[http_server_response.Response[Res]]
	//request request.Request[Req]
	container3.RequestContainer[http_server_request.Request[Req]]
	//handler handler.Handler[Req, Res]
	container2.HandlerContainer[Req, Res]
}

func NewStdExchange[Req any, Res any](
	option StdExchangeOption[Req, Res],
) *StdExchange[Req, Res] {

	return NewStdExchangeParameter(option.Request, option.Response, option.Handler)
}

func NewStdExchangeParameter[Req any, Res any](
	req http_server_request.Request[Req],
	res http_server_response.Response[Res],
	handler func(context.Context, Req, Res) (Res, error),

) *StdExchange[Req, Res] {

	return &StdExchange[Req, Res]{
		ResponseContainer: container.NewStdResponseContainer(res),
		//request:           req,
		RequestContainer: container3.NewStdRequestContainer(req),
		HandlerContainer: container2.NewStdHandlerContainer(handler),
	}
}

//func (receiver *StdExchange[Req, Res]) SetResponse(res response.Response[Res]) {
//
//	receiver.response = res
//}

//func (receiver *StdExchange[Req, Res]) SetRequest(req request.Request[Req]) {
//
//	receiver.request = req
//}
//
//func (receiver *StdExchange[Req, Res]) Request() request.Request[Req] {
//
//	return receiver.request
//}

//func (receiver *StdExchange[Req, Res]) SetHandler(handler handler.Handler[Req, Res]) {
//
//	receiver.handler = handler
//}
//
//func (receiver *StdExchange[Req, Res]) Handler() handler.Handler[Req, Res] {
//
//	return receiver.handler
//}

func (receiver *StdExchange[Req, Res]) Handle(h handleable.Handleable) error {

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
