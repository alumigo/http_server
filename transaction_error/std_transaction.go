package transaction_error

//
//import (
//	encoder2 "github.com/aeralia/http_server/encoder"
//	"github.com/aeralia/http_server/handleable"
//	"github.com/aeralia/http_server/handler"
//	"github.com/aeralia/http_server/request"
//	container3 "github.com/aeralia/http_server/request/container"
//	"github.com/aeralia/http_server/response"
//	"github.com/aeralia/http_server/response/container"
//)
//
////type responseContainer[Res any] response_container.ResponseContainer[Res]
////type decoderContainers[StdRequest any] decoders_container.DecodersContainer[StdRequest]
////type handlerContainer[StdRequest error, Res any] handler_error_container.HandlerErrorContainerContainer[StdRequest, Res]
//
//// StdErrorExchangeOption defines configuration options for initializing a StdErrorExchange instance.
//// It specifies decoders, a response handler, and a request-response handler function.
////type StdErrorExchangeOption[StdRequest error, Res any] struct {
////	//Decoders []decoder.Decoder[StdRequest]
////	Request  request.RequestError[StdRequest]
////	Response response.Response[Res]
////	Handler  handler.Handler[StdRequest, Res]
////}
//
//// StdErrorExchange represents a generic structure for handling error requests and responses in a standardized manner.
//// It combines response management, decoder handling, and request-response processing functionality.
//type StdErrorExchange[Req error, Res any] struct {
//	container.ResponseContainer[response.Response[Res]]
//	//container2.DecodersContainer[StdRequest]
//	container3.RequestContainer[request.RequestError[Req]]
//	//DecodersContainer[StdRequest]
//	handler.Handler[Req, Res]
//	priority int
//}
//
//// NewStdErrorExchange initializes and returns a new StdErrorExchange instance using the specified option configuration.
////func NewStdErrorExchange[StdRequest error, Res any](
////	option StdErrorExchangeOption[StdRequest, Res],
////) *StdErrorExchange[StdRequest, Res] {
////
////	return NewStdErrorExchangeParameter(option.Request, option.Response, option.Handler)
////}
//
//// NewStdErrorExchangeParameter creates a new StdErrorExchange instance with the provided decoders, response, and handler.
//func NewStdErrorExchange[Req error, Res any /*, Err error*/](
//	priority int,
//	decoders request.RequestError[Req],
//	res response.Response[Res],
//	handler handler.Handler[Req, Res],
//) *StdErrorExchange[Req, Res] {
//
//	return &StdErrorExchange[Req, Res]{
//		ResponseContainer: container.NewStdResponseContainer(res),
//		RequestContainer:  container3.NewStdRequestContainer[request.RequestError[Req]](decoders),
//		Handler:           handler,
//		priority:          priority,
//	}
//}
//
//func (receiver *StdErrorExchange[Req, Res]) Priority() int {
//
//	return receiver.priority
//}
//
//func (receiver *StdErrorExchange[Req, Res]) Handle(h handleable.HandleableErrorGetter[Req]) error {
//	//func (receiver *StdErrorExchange[Req, Res]) Handle(err Err, res http.ResponseWriter, req *http.Request) error {
//
//	data, err := receiver.RequestContainer.Request().Handle(h.Error(), h.Request())
//	if err != nil {
//		return err
//	}
//
//	Response := receiver.Response()
//
//	encoder, resBody, err := Response.Handle(h.Request())
//	if err != nil {
//		return err
//	}
//
//	ctx := h.Request().Context()
//
//	resBody, err = receiver.Handler(ctx, data, resBody)
//	if err != nil {
//		return err
//	}
//
//	parameter := encoder2.Parameter[Res]{
//		Request:     h.Request(),
//		StatusCode:  Response.Status(),
//		Data:        resBody,
//		Context:     ctx,
//		Writer:      h.Response(),
//		ContentType: encoder.MediaType,
//	}
//
//	err = encoder.Encoder.Encode(parameter)
//	if err != nil {
//		return err
//	}
//	return nil
//}
