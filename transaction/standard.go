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
	config StandardConfig[Req, Res]
	ComposeFromTyped[Req, Res]
}

func NewStandardConfig[Req any, Res any](
	config StandardConfig[Req, Res],
) *Standard[Req, Res] {

	result := &Standard[Req, Res]{
		config: config,
	}
	result.ComposeFromTyped = ComposeFromTyped[Req, Res]{
		ComposeTransaction: result,
	}

	return result
}

func NewStandard[Req any, Res any](
	req request.Request[Req],
	res response.Response[Res],
	handler handler.Handler[Req, Res],
) *Standard[Req, Res] {

	return NewStandardConfig[Req, Res](StandardConfig[Req, Res]{
		Request:  req,
		Response: res,
		Handler:  handler,
	})

}

func (this *Standard[Req, Res]) Request() request.Request[Req] {

	return this.config.Request
}

func (this *Standard[Req, Res]) Response() response.Response[Res] {

	return this.config.Response
}

func (this *Standard[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	reqBody, err := this.Request().Handle(reqHttp)
	if err != nil {
		return err
	}

	res := this.Response()

	param := &handler.Param[Req, Res]{
		Request:  reqBody,
		Response: res.Body(),
		Context:  reqHttp.Context(),
	}

	err = this.config.Handler(param)
	if err != nil {
		return err
	}

	return res.Handle(reqHttp, rs, param.Response)

}
