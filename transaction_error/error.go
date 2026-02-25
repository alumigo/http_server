package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
)

type ErrorT[Req any, Res any, Err error] interface {
	ComposeErrorT[Req, Res, Err]
	Error
}

type ComposeErrorT[Req any, Res any, Err error] interface {
	RequestT() request.HandlerT[Req]
	ResponseT() response.ResponseT[Res]
	HandleT(*http.Request, http.ResponseWriter, Err) error
}

type Error interface {
	Request() request.Handler
	Response() response.Response
	Handle(*http.Request, http.ResponseWriter, error) error
}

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
////type responseContainer[TransformerSchema any] response_container.ResponseContainer[TransformerSchema]
////type decoderContainers[StdRequest any] decoders_container.DecodersContainer[StdRequest]
////type handlerContainer[StdRequest error, TransformerSchema any] handler_error_container.HandlerErrorContainerContainer[StdRequest, TransformerSchema]
//
//// StdErrorExchangeOption defines configuration options for initializing a StdErrorExchange instance.
//// It specifies decoders, a response handler, and a request-response handler function.
////type StdErrorExchangeOption[StdRequest error, TransformerSchema any] struct {
////	//DecodersT []decoder.DecoderT[StdRequest]
////	RequestT  request.RequestError[StdRequest]
////	ResponseT response.ResponseT[TransformerSchema]
////	HandlerT  handler.HandlerT[StdRequest, TransformerSchema]
////}
//
//// StdErrorExchange represents a generic structure for handling error requests and responses in a standardized manner.
//// It combines response management, decoder handling, and request-response processing functionality.
//type StdErrorExchange[Req error, TransformerSchema any] struct {
//	container.ResponseContainer[response.ResponseT[TransformerSchema]]
//	//container2.DecodersContainer[StdRequest]
//	container3.RequestContainer[request.RequestError[Req]]
//	//DecodersContainer[StdRequest]
//	handler.HandlerT[Req, TransformerSchema]
//	priority int
//}
//
//// NewStdErrorExchange initializes and returns a new StdErrorExchange instance using the specified option configuration.
////func NewStdErrorExchange[StdRequest error, TransformerSchema any](
////	option StdErrorExchangeOption[StdRequest, TransformerSchema],
////) *StdErrorExchange[StdRequest, TransformerSchema] {
////
////	return NewStdErrorExchangeParameter(option.RequestT, option.ResponseT, option.HandlerT)
////}
//
//// NewStdErrorExchangeParameter creates a new StdErrorExchange instance with the provided decoders, response, and handler.
//func NewStdErrorExchange[Req error, TransformerSchema any /*, Err error*/](
//	priority int,
//	decoders request.RequestError[Req],
//	res response.ResponseT[TransformerSchema],
//	handler handler.HandlerT[Req, TransformerSchema],
//) *StdErrorExchange[Req, TransformerSchema] {
//
//	return &StdErrorExchange[Req, TransformerSchema]{
//		ResponseContainer: container.NewStdResponseContainer(res),
//		RequestContainer:  container3.NewStdRequestContainer[request.RequestError[Req]](decoders),
//		HandlerT:           handler,
//		priority:          priority,
//	}
//}
//
//func (receiver *StdErrorExchange[Req, TransformerSchema]) Priority() int {
//
//	return receiver.priority
//}
//
//func (receiver *StdErrorExchange[Req, TransformerSchema]) HandleT(h handleable.HandleableErrorGetter[Req]) error {
//	//func (receiver *StdErrorExchange[Req, TransformerSchema]) HandleT(err Err, res http.ResponseWriter, req *http.RequestT) error {
//
//	data, err := receiver.RequestContainer.RequestT().HandleT(h.Error(), h.RequestT())
//	if err != nil {
//		return err
//	}
//
//	ResponseT := receiver.ResponseT()
//
//	encoder, resBody, err := ResponseT.HandleT(h.RequestT())
//	if err != nil {
//		return err
//	}
//
//	ctx := h.RequestT().Context()
//
//	resBody, err = receiver.HandlerT(ctx, data, resBody)
//	if err != nil {
//		return err
//	}
//
//	parameter := encoder2.Parameter[TransformerSchema]{
//		RequestT:     h.RequestT(),
//		StatusCode:  ResponseT.Status(),
//		Data:        resBody,
//		Context:     ctx,
//		Writer:      h.ResponseT(),
//		ContentType: encoder.MediaType,
//	}
//
//	err = encoder.EncoderT.EncodeT(parameter)
//	if err != nil {
//		return err
//	}
//	return nil
//}
