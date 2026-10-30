package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction/handler"
)

type StandardConfig[Req, Res, HandlerData any] struct {
	Response response.Response[Res]
	Request  request.Request[Req]
	Handler  handler.Handler[Req, Res, HandlerData]
}

type Standard[Req, Res, HandlerData any] struct {
	config StandardConfig[Req, Res, HandlerData]
	ComposeFromTyped[Req, Res]
}

func NewStandardConfig[Req, Res, HandlerData any](
	config StandardConfig[Req, Res, HandlerData],
) *Standard[Req, Res, HandlerData] {

	result := &Standard[Req, Res, HandlerData]{
		config: config,
	}
	result.ComposeFromTyped = ComposeFromTyped[Req, Res]{
		ComposeTransaction: result,
	}

	return result
}

func NewStandard[Req, Res, HandlerData any](
	req request.Request[Req],
	res response.Response[Res],
	handler handler.Handler[Req, Res, HandlerData],
) *Standard[Req, Res, HandlerData] {

	return NewStandardConfig[Req, Res](StandardConfig[Req, Res, HandlerData]{
		Request:  req,
		Response: res,
		Handler:  handler,
	})

}

func (this *Standard[Req, Res, HandlerData]) Request() request.Request[Req] {

	return this.config.Request
}

func (this *Standard[Req, Res, HandlerData]) Response() response.Response[Res] {

	return this.config.Response
}

func (this *Standard[Req, Res, HandlerData]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	reqBody, err := this.Request().Handle(reqHttp)
	if err != nil {
		return err
	}

	res := this.Response()

	param := &handler.Parameter[Req, Res, HandlerData]{
		Request:  reqBody,
		Response: res.Body(),
		//Context:     reqHttp.Context(),
		HttpRequest: reqHttp,
	}

	err = this.config.Handler(param)
	if err != nil {
		return err
	}

	return res.Handle(reqHttp, rs, param.Response)

}
