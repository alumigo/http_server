package transaction_error

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction_error/handler"
)

type StandardConfig[Req any, Res any, Err error, Data any] struct {
	Response response.Response[Res]
	Request  request.Handler[Req]
	Handler  handler.Handler[Req, Res, Err, Data]
}

type Standard[Req, Res any, Err error, Data any] struct {
	config StandardConfig[Req, Res, Err, Data]
	ComposeFromTyped[Req, Res, Err]
}

func NewStandard[Req, Res any, Err error, Data any](
	req request.Handler[Req],
	res response.Response[Res],
	handler handler.Handler[Req, Res, Err, Data],
) *Standard[Req, Res, Err, Data] {

	result := &Standard[Req, Res, Err, Data]{
		config: StandardConfig[Req, Res, Err, Data]{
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

func (this *Standard[Req, Res, Err, Data]) Request() request.Handler[Req] {

	return this.config.Request
}

func (this *Standard[Req, Res, Err, Data]) Response() response.Response[Res] {

	return this.config.Response
}

func (this *Standard[Req, Res, Err, Data]) Handle(
	httpRequest *http.Request,
	responseWriter http.ResponseWriter,
	value Err,
) (bool, error) {

	reqBody, err := this.Request().Handle(httpRequest)
	if err != nil {
		return false, err
	}

	res := this.Response()

	param := &handler.Parameter[Req, Res, Err, Data]{
		Request:  reqBody,
		Response: res.Body(),
		//Context:     httpRequest.Context(),
		Error:       value,
		HttpRequest: httpRequest,
	}

	var ok bool
	ok, err = this.config.Handler(param)
	if !ok || err != nil {
		return ok, err
	}

	err = res.Handle(httpRequest, responseWriter, param.Response)
	return err == nil, err

}
