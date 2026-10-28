package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction_error/handler"
)

type StandardConfig[Req any, Res any, Err error] struct {
	Response response.Response[Res]
	Request  request.Handler[Req]
	Handler  handler.Handler[Req, Res, Err]
}

type Standard[Req any, Res any, Err error] struct {
	config StandardConfig[Req, Res, Err]
	ComposeFromTyped[Req, Res, Err]
}

func NewStandard[Req any, Res any, Err error](
	req request.Handler[Req],
	res response.Response[Res],
	handler handler.Handler[Req, Res, Err],
) *Standard[Req, Res, Err] {

	result := &Standard[Req, Res, Err]{
		config: StandardConfig[Req, Res, Err]{
			Response: res,
			Request:  req,
			Handler:  handler,
		},
	}

	result.ComposeFromTyped = ComposeFromTyped[Req, Res, Err]{
		ComposeError: result,
	}

	return result
}

func (this *Standard[Req, Res, Err]) Request() request.Handler[Req] {

	return this.config.Request
}

func (this *Standard[Req, Res, Err]) Response() response.Response[Res] {

	return this.config.Response
}

func (this *Standard[Req, Res, Err]) Handle(
	httpRequest *http.Request,
	responseWriter http.ResponseWriter,
	value Err,
) (bool, error) {

	reqBody, err := this.Request().Handle(httpRequest)
	if err != nil {
		return false, err
	}

	res := this.Response()

	param := &handler.Param[Req, Res, Err]{
		Request:  reqBody,
		Response: res.Body(),
		Context:  httpRequest.Context(),
		Error:    value,
	}

	var ok bool
	ok, err = this.config.Handler(param)
	if !ok || err != nil {
		return ok, err
	}

	err = res.Handle(httpRequest, responseWriter, param.Response)
	return err == nil, err

}
