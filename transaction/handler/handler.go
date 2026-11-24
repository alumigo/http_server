package handler

import (
	"net/http"

	"github.com/alumigo/http_server/encoder"
	"github.com/elnormous/contenttype"
)

type Handler[Req, Res, Data any] func(*Parameter[Req, Res, Data]) error

type ParameterS[Req, Res any] = Parameter[Req, Res, any]
type PS[Req, Res any] = ParameterS[Req, Res]
type ParamS[Req, Res any] = ParameterS[Req, Res]

type P[Req, Res, Data any] = Parameter[Req, Res, Data]
type Param[Req, Res, Data any] = Parameter[Req, Res, Data]

type Parameter[Req, Res, Data any] struct {

	// Request
	// request payload, intended for pure data from http request
	Request Req

	// Response
	// response payload, intended for pure data for http response
	Response Res
	//Context     context.Context

	// Data
	// custom data, intended for data between handler
	// this is outside the transaction or request/response lifecycle
	// and must be manually managed
	Data Data

	HttpRequest *http.Request
	StatusCode  int

	Encoder ParameterEncoder[Res]
}

type ParameterEncoder[Res any] struct {
	Headers     []encoder.Encoder[Res]
	Body        encoder.Encoder[Res]
	ContentType contenttype.MediaType
}

func (this *Parameter[Req, Res, Data]) WithData[NewData any](data NewData) *Parameter[Req, Res, NewData] {

	return &Parameter[Req, Res, NewData]{
		Request:     this.Request,
		Response:    this.Response,
		Data:        data,
		HttpRequest: this.HttpRequest,
	}
}
