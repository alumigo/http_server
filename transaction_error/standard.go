package transaction_error

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction_error/handler"
)

type Standard[Req any, Res any, Err error, Data any] struct {
	transaction.ComposeStatus

	transaction.ComposeInitialize
	transaction.ComposeDecoder[Req]
	transaction.ComposeRequest[Req]
	transaction.ComposeData[Data]

	transaction.ComposeEncoder[Res]
	transaction.ComposeResponse[Res]

	transaction.ComposeRequestFromTyped[Req]
	transaction.ComposeResponseFromTyped[Res]

	ComposeHandler[Req, Res, Err, Data]
	ComposeFromTyped[Err]
}

func NewDefault[Req, Res any, Err error, Data any]() *Standard[Req, Res, Err, Data] {

	return NewStandard[Req, Res, Err, Data](500, nil, nil, nil, nil, nil)
}

func NewStandard[Req, Res any, Err error, Data any](
	status int,
	request function.Factory[Req],
	decoder []decoder.Decoder[Req],
	response function.Factory[Res],
	encoder []encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Err, Data],
) *Standard[Req, Res, Err, Data] {

	this := &Standard[Req, Res, Err, Data]{}

	this.ComposeRequestFromTyped.Transaction = this
	this.ComposeResponseFromTyped.Transaction = this
	this.ComposeFromTyped.TransactionError = this

	this.SetStatus(status)
	this.SetRequest(request)
	this.SetDecoder(decoder...)
	this.SetResponse(response)
	this.SetEncoder(encoder...)
	this.SetHandler(handler)

	return this
}

func (this *Standard[Req, Res, Err, Custom]) Handle(httpRequest *http.Request, writer http.ResponseWriter, value Err) (ok bool, err error) {

	// ctx check
	if err = httpRequest.Context().Err(); err != nil {
		return
	}

	for _, f := range this.ComposeInitialize.Initialize() {
		err = f(httpRequest)
		if err != nil {
			return
		}
	}

	handlerParam := &handler.Parameter[Req, Res, Err, Custom]{
		Data:     this.ComposeData.Data(),
		Request:  this.ComposeRequest.Request(),
		Response: this.ComposeResponse.Response(),

		StatusCode:  this.Status(),
		HttpRequest: httpRequest,

		Error: value,
	}

	handlerParam.Request, err = this.ComposeDecoder.Decode(handlerParam.Request, httpRequest)
	if err != nil {
		return
	}

	handlerParam.Encoder, err = this.ComposeEncoder.GetEncoderForRequest(httpRequest)
	if err != nil {
		return
	}

	if this.handler != nil {

		// ctx check
		if err = httpRequest.Context().Err(); err != nil {
			return
		}

		ok, err = this.handler(handlerParam)
		if !ok || err != nil {
			return
		}
	}

	err = this.ComposeEncoder.Encode(transaction.ComposeEncoderHandleParam[Res]{
		HttpRequest:    httpRequest,
		Response:       handlerParam.Response,
		StatusCode:     this.Status(),
		ResponseWriter: writer,
		ContentType:    handlerParam.Encoder.ContentType,
		Encoder: transaction.ComposeEncoderHandleParamEncoder[Res]{
			Headers: handlerParam.Encoder.Headers,
			Body:    handlerParam.Encoder.Body,
		},
	})

	return err == nil, err

}
