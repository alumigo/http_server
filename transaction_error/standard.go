package transaction_error

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction_error/handler"
)

//type StandardConfig[Req any, Res any, Err error, Data any] struct {
//	Response response.Response[Res]
//	Request  request.Handler[Req]
//	Handler  handler.Handler[Req, Res, Err, Data]
//}

type Standard[Req any, Res any, Err error, Data any] struct {
	transaction.ComposeStatus
	transaction.ComposeRequest[Req]
	transaction.ComposeResponse[Res]
	transaction.ComposeRequestFromTyped[Req]
	transaction.ComposeResponseFromTyped[Res]

	ComposeHandler[Req, Res, Err, Data]
	ComposeFromTyped[Err]

	//config StandardConfig[Req, Res, Err, Data]
	//ComposeFromTyped[Req, Res, Err]
}

func NewDefault[Req, Res any, Err error, Data any]() *Standard[Req, Res, Err, Data] {

	return NewStandard[Req, Res, Err, Data](500, nil, nil, nil, nil, nil)
}

func NewStandard[Req, Res any, Err error, Data any](
	status uint16,
	request function.Factory[Req],
	decoder decoder.Decoder[Req],
	response function.Factory[Res],
	encoder encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Err, Data],
) *Standard[Req, Res, Err, Data] {

	this := &Standard[Req, Res, Err, Data]{}

	this.ComposeRequestFromTyped.Transaction = this
	this.ComposeResponseFromTyped.Transaction = this
	this.ComposeFromTyped.TransactionError = this

	this.SetStatus(status)
	this.SetRequest(request)
	this.SetDecoder(decoder)
	this.SetResponse(response)
	this.SetEncoder(encoder)
	this.SetHandler(handler)

	return this
}

//func (this *Standard[Req, Res, Err, Data]) Request() request.Handler[Req] {
//
//	return this.config.Request
//}
//
//func (this *Standard[Req, Res, Err, Data]) Response() response.Response[Res] {
//
//	return this.config.Response
//}

func (this *Standard[Req, Res, Err, Data]) Handle(
	httpRequest *http.Request,
	responseWriter http.ResponseWriter,
	value Err,
) (bool, error) {

	request, err := this.ComposeRequest.Handle(httpRequest)
	if err != nil {
		return false, err
	}

	param := &handler.Parameter[Req, Res, Err, Data]{
		Request:     request,
		Response:    this.Response(),
		Error:       value,
		HttpRequest: httpRequest,
	}

	if this.handler != nil {

		var ok bool
		ok, err = this.handler(param)
		if !ok || err != nil {
			return ok, err
		}

		err = this.ComposeResponse.Handle(this.Status(), param.Response, httpRequest, responseWriter)
		return err == nil, err
	}

	return false, value

}
