package transaction_error

import (
	"net/http"

	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/request"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/transaction"
)

type StdError[Req any, Res any, Err error] struct {
	//container.ResponseContainer[response.ResponseT[Res]]
	////request request.RequestT[StdRequest]
	//container3.RequestContainer[request.HandlerT[Req]]
	////handler handler.HandlerT[StdRequest, Res]
	//container2.HandlerContainer[*handler.ParamError[Req, Res, Err]]

	handler transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res, *handler.ParamError[Req, Res, Err]]

	WrapTransactionError[Req, Res, Err]
}

func NewError[Req any, Res any, Err error](
	req request.HandlerT[Req],
	res response.ResponseT[Res],
	Handler handler.Handler[*handler.ParamError[Req, Res, Err]],

	// ) *StdError[Req, Res] {
) *StdError[Req, Res, Err] {

	result := &StdError[Req, Res, Err]{
		//ResponseContainer: container.NewStdResponseContainer(res),
		//RequestContainer:  container3.NewStdRequestContainer(req),
		//HandlerContainer:  container2.NewStdHandlerContainer(handler),

		handler: transaction.ComposeHandler[request.HandlerT[Req], response.ResponseT[Res], Req, Res, *handler.ParamError[Req, Res, Err]]{
			Request:  req,
			Response: res,
			Handler:  Handler,
		},
	}

	result.WrapTransactionError = WrapTransactionError[Req, Res, Err]{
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

func (receiver *StdError[Req, Res, Err]) HandleT(req *http.Request, res http.ResponseWriter, err Err) error {

	return receiver.handler.HandleT(req, res, func(h *handler.Param[Req, Res]) *handler.ParamError[Req, Res, Err] {
		return &handler.ParamError[Req, Res, Err]{
			Param: *h,
			Error: err,
		}
	})

	//base := transaction.NewBase(receiver.RequestT(), receiver.ResponseT(), func(p *handler.Param[Req, Res]) error {
	//
	//	e := receiver.HandlerContainer.HandleT(&handler.ParamError[Req, Res, Err]{
	//		Param: *p,
	//		Error: err,
	//	})
	//
	//	return e
	//
	//})
	//
	//return base.Handle(req, res)

}
