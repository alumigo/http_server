package transaction

import "github.com/alumigo/http_server/transaction/handler"

type ComposeHandler[Req, Res, HandlerData any] struct {
	handler handler.Handler[Req, Res, HandlerData]
}

func (this *ComposeHandler[Req, Res, HandlerData]) SetHandler(handler handler.Handler[Req, Res, HandlerData]) {

	this.handler = handler

}

func (this *ComposeHandler[Req, Res, HandlerData]) Handler() handler.Handler[Req, Res, HandlerData] {

	return this.handler
}
