package transaction

import "github.com/alumigo/http_server/transaction/handler"

type ComposeHandler[Req, Res, HandlerData any] struct {
	handler handler.Handler[Req, Res, HandlerData]
}

func (this *ComposeHandler[Req, Res, HandlerData]) SetHandler(handlers ...handler.Handler[Req, Res, HandlerData]) {

	switch len(handlers) {
	case 0:
		return
	case 1:
		this.handler = handlers[0]
	default:
		this.handler = handler.Handlers(handlers...)
	}

}

func (this *ComposeHandler[Req, Res, HandlerData]) Handler() handler.Handler[Req, Res, HandlerData] {

	return this.handler
}
