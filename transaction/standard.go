package transaction

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	errors2 "github.com/alumigo/http_server/errors"
	"github.com/alumigo/http_server/transaction/handler"
)

type Standard[Req, Res, Custom any] struct {
	ComposeStatus
	ComposeMethod
	ComposePath

	ComposeInitialize
	ComposeRequestValidator[Req]
	ComposeDecoder[Req]
	ComposeRequest[Req]
	ComposeData[Custom]

	ComposeEncoder[Res]
	ComposeResponse[Res]

	ComposeHandler[Req, Res, Custom]

	ComposeRequestFromTyped[Req]
	ComposeResponseFromTyped[Res]
}

func NewGet[Req, Res, Custom any](
	path string,
	req function.Factory[Req],
	decoder []decoder.Decoder[Req],
	res function.Factory[Res],
	encoder []encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Custom],
) *Standard[Req, Res, Custom] {

	return NewStandard(200, http.MethodGet, path, req, decoder, res, encoder, handler)
}

func NewDefault[Req, Res, Custom any]() *Standard[Req, Res, Custom] {

	return NewStandard[Req, Res, Custom](200, "GET", "/", nil, nil, nil, nil, nil)
}

func NewStandard[Req, Res, Custom any](
	status int,
	method string,
	path string,
	req function.Factory[Req],
	decoder []decoder.Decoder[Req],
	res function.Factory[Res],
	encoder []encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Custom],
) *Standard[Req, Res, Custom] {

	this := &Standard[Req, Res, Custom]{}

	this.ComposeRequestFromTyped.Transaction = this
	this.ComposeResponseFromTyped.Transaction = this

	this.SetStatus(status)
	this.SetMethod(method)
	this.SetPath(path)
	this.SetRequest(req)
	this.SetDecoder(decoder...)
	this.SetResponse(res)
	this.SetEncoder(encoder...)
	this.SetHandler(handler)

	return this

}

func (this *Standard[Req, Res, Custom]) Handle(httpRequest *http.Request, writer http.ResponseWriter) (err error) {

	// ctx check
	if err = httpRequest.Context().Err(); err != nil {
		return err
	}

	for _, f := range this.ComposeInitialize.Initialize() {
		err = f(httpRequest)
		if err != nil {
			return err
		}
	}

	handlerParam := &handler.Parameter[Req, Res, Custom]{
		Data:     this.ComposeData.Data(),
		Request:  this.ComposeRequest.Request(),
		Response: this.ComposeResponse.Response(),

		HttpRequest: httpRequest,
		StatusCode:  this.Status(),
	}

	handlerParam.Request, err = this.ComposeDecoder.Decode(handlerParam.Request, httpRequest)
	if err != nil {
		return err
	}

	err = this.ComposeRequestValidator.ValidateRequest(handlerParam.Request)
	if err != nil {
		return errors2.NewInput(err)
	}

	handlerParam.Encoder, err = this.ComposeEncoder.GetEncoderForRequest(httpRequest)
	if err != nil {
		return err
	}

	if this.handler != nil {

		// ctx check
		if err = httpRequest.Context().Err(); err != nil {
			return err
		}

		err = this.handler(handlerParam)
		if err != nil {
			return err
		}
	}

	err = this.ComposeEncoder.Encode(ComposeEncoderHandleParam[Res]{
		HttpRequest:    httpRequest,
		Response:       handlerParam.Response,
		StatusCode:     this.Status(),
		ResponseWriter: writer,
		ContentType:    handlerParam.Encoder.ContentType,
		Encoder: ComposeEncoderHandleParamEncoder[Res]{
			Headers: handlerParam.Encoder.Headers,
			Body:    handlerParam.Encoder.Body,
		},
	})

	return err

}
