package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction/handler"
)

type StandardConfig[Req any, Res any] struct {
	Response response.Response[Res]
	Request  request.Request[Req]
	Handler  handler.Handler[Req, Res]
}

type Standard[Req any, Res any] struct {
	ComposeHandler ComposeHandler[request.Request[Req], response.Response[Res], Req, Res /*, *handler.Param[T, TransformerSchema]*/]
	Handler        handler.Handler[Req, Res]
	ComposeFromTyped[Req, Res]
}

func NewStandardConfig[Req any, Res any](
	config StandardConfig[Req, Res],
) *Standard[Req, Res] {

	return NewStandard(config.Request, config.Response, config.Handler)
}

func NewStandard[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler handler.Handler[Req, Res],
) *Standard[Req, Res] {

	result := &Standard[Req, Res]{
		Handler: handler,
		ComposeHandler: ComposeHandler[request.Request[Req], response.Response[Res], Req, Res]{
			Requests:  req,
			Responses: res,
		},
	}
	result.ComposeFromTyped = ComposeFromTyped[Req, Res]{
		ComposeTransaction: result,
	}

	return result

}

func (this *Standard[Req, Res]) Request() request.Request[Req] {

	return this.ComposeHandler.Requests
}

func (this *Standard[Req, Res]) Response() response.Response[Res] {

	return this.ComposeHandler.Responses
}

func (this *Standard[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	result, err := this.ComposeHandler.PreHandle(reqHttp)
	if err != nil {
		return err
	}

	param := &result.Param

	err = this.Handler(param)
	if err != nil {
		return err
	}

	return this.ComposeHandler.PostHandle(reqHttp, rs, result)

}
