package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
	"github.com/aeralia/http_server/transaction_error/handler"
)

type TransactionErrorOpt[Req any, Res any, Err error] struct {
	Response response.ResponseT[Res]
	Request  request.HandlerT[Req]
}

type StdError[Req any, Res any, Err error] struct {
	handler transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res /*, *handler.ParamError[T, TransformerSchema, Err]*/]
	Handler handler.Handler[Req, Res, Err]

	ComposeTransactionErrorT[Req, Res, Err]
}

func NewError[Req any, Res any, Err error](
	req request.HandlerT[Req],
	res response.ResponseT[Res],
	Handler handler.Handler[Req, Res, Err],
) *StdError[Req, Res, Err] {

	result := &StdError[Req, Res, Err]{

		handler: transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res /*, *handler.ParamError[T, TransformerSchema, Err]*/]{
			Request:  req,
			Response: res,
		},
		Handler: Handler,
	}

	result.ComposeTransactionErrorT = ComposeTransactionErrorT[Req, Res, Err]{
		ComposeErrorT: result,
	}

	return result
}

func (receiver *StdError[Req, Res, Err]) RequestT() request.HandlerT[Req] {

	return receiver.handler.Request
}

func (receiver *StdError[Req, Res, Err]) ResponseT() response.ResponseT[Res] {

	return receiver.handler.Response
}

func (receiver *StdError[Req, Res, Err]) HandleT(req *http.Request, res http.ResponseWriter, Er Err) error {

	result, err := receiver.handler.PreHandle(req)
	if err != nil {
		return err
	}

	param := &handler.Param[Req, Res, Err]{
		Param: result.Param,
		Error: Er,
	}

	err = receiver.Handler(param)
	if err != nil {
		return err
	}

	return receiver.handler.PostHandle(req, res, result)

}
