package http_server_exchange

import (
	encoder2 "github.com/aeralia/http_server/http_server_encoder"
	"github.com/aeralia/http_server/http_server_exchange/handleable"
	"github.com/aeralia/http_server/http_server_handler"
	"github.com/aeralia/http_server/http_server_request"
	container3 "github.com/aeralia/http_server/http_server_request/container"
	"github.com/aeralia/http_server/http_server_response"
	"github.com/aeralia/http_server/http_server_response/container"
)

//type responseContainer[Res any] response_container.ResponseContainer[Res]
//type decoderContainers[Req any] decoders_container.DecodersContainer[Req]
//type handlerContainer[Req error, Res any] handler_error_container.HandlerErrorContainerContainer[Req, Res]

// StdErrorExchangeOption defines configuration options for initializing a StdErrorExchange instance.
// It specifies decoders, a response handler, and a request-response handler function.
//type StdErrorExchangeOption[Req error, Res any] struct {
//	//Decoders []decoder.Decoder[Req]
//	Request  request.RequestError[Req]
//	Response response.Response[Res]
//	Handler  handler.Handler[Req, Res]
//}

// StdErrorExchange represents a generic structure for handling error requests and responses in a standardized manner.
// It combines response management, decoder handling, and request-response processing functionality.
type StdErrorExchange[Req error, Res any] struct {
	container.ResponseContainer[http_server_response.Response[Res]]
	//container2.DecodersContainer[Req]
	container3.RequestContainer[http_server_request.RequestError[Req]]
	//DecodersContainer[Req]
	http_server_handler.Handler[Req, Res]
	priority int
}

// NewStdErrorExchange initializes and returns a new StdErrorExchange instance using the specified option configuration.
//func NewStdErrorExchange[Req error, Res any](
//	option StdErrorExchangeOption[Req, Res],
//) *StdErrorExchange[Req, Res] {
//
//	return NewStdErrorExchangeParameter(option.Request, option.Response, option.Handler)
//}

// NewStdErrorExchangeParameter creates a new StdErrorExchange instance with the provided decoders, response, and handler.
func NewStdErrorExchange[Req error, Res any](
	priority int,
	decoders http_server_request.RequestError[Req],
	res http_server_response.Response[Res],
	handler http_server_handler.Handler[Req, Res],
) *StdErrorExchange[Req, Res] {

	return &StdErrorExchange[Req, Res]{
		ResponseContainer: container.NewStdResponseContainer(res),
		RequestContainer:  container3.NewStdRequestContainer[http_server_request.RequestError[Req]](decoders),
		Handler:           handler,
		priority:          priority,
	}
}

func (receiver *StdErrorExchange[Req, Res]) Priority() int {

	return receiver.priority
}

func (receiver *StdErrorExchange[Req, Res]) Handle(h handleable.HandleableErrorGetter[Req]) error {

	data, err := receiver.RequestContainer.Request().Handle(h.Error(), h.Request())
	if err != nil {
		return err
	}

	Response := receiver.Response()

	encoder, resBody, err := Response.Handle(h.Request())
	if err != nil {
		return err
	}

	ctx := h.Request().Context()

	resBody, err = receiver.Handler(ctx, data, resBody)
	if err != nil {
		return err
	}

	parameter := encoder2.Parameter[Res]{
		Request:     h.Request(),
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
