package transaction

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction/handler"
)

//type StandardConfig[Req, Res, Custom any] struct {
//	Response response.Response[Res]
//	Request  request.Request[Req]
//	Handler  handler.Handler[Req, Res, Custom]
//}

type Standard[Req, Res, Custom any] struct {
	ComposeStatus
	ComposeMethod
	ComposePath
	ComposeRequest[Req]
	ComposeResponse[Res]
	ComposeHandler[Req, Res, Custom]

	ComposeRequestFromTyped[Req]
	ComposeResponseFromTyped[Res]
	//config StandardConfig[Req, Res, Custom]
	//ComposeFromTyped[Req, Res]
}

//func NewStandardConfig[Req, Res, Custom any](
//// config StandardConfig[Req, Res, Custom],
//) *Standard[Req, Res, Custom] {
//
//	result := &Standard[Req, Res, Custom]{
//		config: config,
//	}
//	result.ComposeFromTyped = ComposeFromTyped[Req, Res]{
//		ComposeTransaction: result,
//	}
//
//	return result
//}

func NewGet[Req, Res, Custom any](
	path string,
	req function.Factory[Req],
	decoder decoder.Decoder[Req],
	res function.Factory[Res],
	encoder encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Custom],
) *Standard[Req, Res, Custom] {

	return NewStandard(200, http.MethodGet, path, req, decoder, res, encoder, handler)
}

func NewDefault[Req, Res, Custom any]() *Standard[Req, Res, Custom] {

	return NewStandard[Req, Res, Custom](200, "GET", "/", nil, nil, nil, nil, nil)
}

func NewStandard[Req, Res, Custom any](
	status uint16,
	method string,
	path string,
	req function.Factory[Req],
	decoder decoder.Decoder[Req],
	res function.Factory[Res],
	encoder encoder.Encoder[Res],
	handler handler.Handler[Req, Res, Custom],
) *Standard[Req, Res, Custom] {

	this := &Standard[Req, Res, Custom]{}

	this.ComposeRequestFromTyped.Transaction = this
	this.ComposeResponseFromTyped.Transaction = this

	this.SetStatus(status)
	this.SetMethod(method)
	this.SetPath(path)
	this.SetRequest(req)
	this.SetDecoder(decoder)
	this.SetResponse(res)
	this.SetEncoder(encoder)
	this.SetHandler(handler)

	return this

}

//func (this *Standard[Req, Res, Custom]) SetHandler(handler handler.Handler[Req, Res, Custom]) {
//
//	this.handler = handler
//
//}
//
//func (this *Standard[Req, Res, Custom]) Handler() handler.Handler[Req, Res, Custom] {
//
//	return this.handler
//}

//func (this *Standard[Req, Res, Custom]) Request() request.Request[Req] {
//
//	return this.config.Request
//}
//
//func (this *Standard[Req, Res, Custom]) Response() response.Response[Res] {
//
//	return this.config.Response
//}

func (this *Standard[Req, Res, Custom]) Handle(httpRequest *http.Request, writer http.ResponseWriter) error {

	// ctx check
	if err := httpRequest.Context().Err(); err != nil {
		return err
	}

	reqBody, err := this.ComposeRequest.Handle(httpRequest)
	if err != nil {
		return err
	}

	res := this.Response()

	param := &handler.Parameter[Req, Res, Custom]{
		Request:     reqBody,
		Response:    res,
		HttpRequest: httpRequest,
	}

	if this.handler != nil {

		// ctx check
		if err = httpRequest.Context().Err(); err != nil {
			return err
		}

		err = this.handler(param)
		if err != nil {
			return err
		}
	}

	return this.ComposeResponse.Handle(this.status, param.Response, httpRequest, writer)

}
