package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction/handler"
)

type TransactionOpt[Req any, Res any] struct {
	Response response.ResponseT[Res]
	Request  request.RequestT[Req]
	Handler  handler.Handler[Req, Res]
}

type StdTransaction[Req any, Res any] struct {
	ComposeHandler ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res /*, *handler.Param[T, TransformerSchema]*/]
	Handler        handler.Handler[Req, Res]
	WrapTransaction[Req, Res]
}

func NewTransactionOpt[Req any, Res any](
	option TransactionOpt[Req, Res],
) *StdTransaction[Req, Res] {

	return NewTransaction(option.Request, option.Response, option.Handler)
}

func NewTransaction[Req any, Res any](
	req request.RequestT[Req],
	res response.ResponseT[Res],
	h handler.Handler[Req, Res],

) *StdTransaction[Req, Res] {

	result := &StdTransaction[Req, Res]{
		Handler: h,
		ComposeHandler: ComposeHandler[request.RequestT[Req], response.ResponseT[Res], Req, Res]{
			Request:  req,
			Response: res,
		},
	}
	result.WrapTransaction = WrapTransaction[Req, Res]{
		ComposeTransactionT: result,
	}

	return result

}

func (receiver *StdTransaction[Req, Res]) RequestT() request.RequestT[Req] {

	return receiver.ComposeHandler.Request
}

func (receiver *StdTransaction[Req, Res]) ResponseT() response.ResponseT[Res] {

	return receiver.ComposeHandler.Response
}

func (receiver *StdTransaction[Req, Res]) Handle(reqHttp *http.Request, rs http.ResponseWriter) error {

	result, err := receiver.ComposeHandler.PreHandle(reqHttp)
	if err != nil {
		return err
	}

	param := &result.Param

	err = receiver.Handler(param)
	if err != nil {
		return err
	}

	return receiver.ComposeHandler.PostHandle(reqHttp, rs, result)

}
