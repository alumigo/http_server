package transaction_error

import (
	"net/http"

	"github.com/alumigo/errors"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction"
	"github.com/alumigo/http_server/transaction_error/handler"
)

type StandardConfig[Req any, Res any, Err error] struct {
	Response response.ResponseT[Res]
	Request  request.HandlerT[Req]
}

type Standard[Req any, Res any, Err error] struct {
	handler transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res]
	Handler handler.Handler[Req, Res, Err]
	ComposeFromTyped[Req, Res, Err]
}

func NewStandard[Req any, Res any, Err error](
	req request.HandlerT[Req],
	res response.ResponseT[Res],
	handler handler.Handler[Req, Res, Err],
) *Standard[Req, Res, Err] {

	result := &Standard[Req, Res, Err]{

		handler: transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res /*, *handler.ParamError[T, TransformerSchema, Err]*/]{
			Request:  req,
			Response: res,
		},
		Handler: handler,
	}

	result.ComposeFromTyped = ComposeFromTyped[Req, Res, Err]{
		ComposeErrorT: result,
	}

	return result
}

func (this *Standard[Req, Res, Err]) RequestT() request.HandlerT[Req] {

	return this.handler.Request
}

func (this *Standard[Req, Res, Err]) ResponseT() response.ResponseT[Res] {

	return this.handler.Response
}

func (this *Standard[Req, Res, Err]) HandleT(
	req *http.Request,
	res http.ResponseWriter,
	value Err,
) error {

	result, err := this.handler.PreHandle(req)
	if err != nil {
		return err
	}

	param := &handler.Param[Req, Res, Err]{
		Param: result.Param,
		Error: value,
	}

	ok, err2 := this.Handler(param)
	if err2 != nil {
		return errors.Errors{err2, value}
	}
	if !ok {
		return value
	}

	return this.handler.PostHandle(req, res, result)

}
