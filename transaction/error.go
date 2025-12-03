package transaction

import (
	"net/http"

	"github.com/aeralia/http_server/handler"
	container2 "github.com/aeralia/http_server/handler/container"
	"github.com/aeralia/http_server/request"
	container3 "github.com/aeralia/http_server/request/container"
	"github.com/aeralia/http_server/response"
	"github.com/aeralia/http_server/response/container"
)

type StdError[Req any, Res any, Err error] struct {
	container.ResponseContainer[response.Response[Res]]
	//request request.Request[StdRequest]
	container3.RequestContainer[request.Handler[Req]]
	//handler handler.Handler[StdRequest, Res]
	container2.HandlerContainer[*handler.ParamError[Req, Res, Err]]
}

func NewError[Req any, Res any, Err error](
	req request.Handler[Req],
	res response.Response[Res],
	handler handler.Handler[*handler.ParamError[Req, Res, Err]],

	// ) *StdError[Req, Res] {
) *StdError[Req, Res, Err] {

	return &StdError[Req, Res, Err]{
		ResponseContainer: container.NewStdResponseContainer(res),
		RequestContainer:  container3.NewStdRequestContainer(req),
		HandlerContainer:  container2.NewStdHandlerContainer(handler),
	}
}

func (receiver *StdError[Req, Res, Err]) Handle(req *http.Request, res http.ResponseWriter, err Err) error {

	base := NewBase(receiver.Request(), receiver.Response(), func(p *handler.Param[Req, Res]) error {

		e := receiver.HandlerContainer.Handle(&handler.ParamError[Req, Res, Err]{
			Param: *p,
			Error: err,
		})

		return e

	})

	return base.Handle(req, res)

}
