package transaction_error

import "github.com/alumigo/http_server/transaction_error/handler"

type ComposeHandler[Req, Res any, Err error, Custom any] struct {
	handler handler.Handler[Req, Res, Err, Custom]
}

func (this *ComposeHandler[Req, Res, Err, Custom]) SetHandler(handler handler.Handler[Req, Res, Err, Custom]) {

	this.handler = handler

}

func (this *ComposeHandler[Req, Res, Err, Custom]) Handler() handler.Handler[Req, Res, Err, Custom] {

	return this.handler
}
