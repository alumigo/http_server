package handler_error_container

//
//import (
//	"context"
//	"gogon/http_server/handler"
//)
//
//type StdContainer[Req any, Res any] struct {
//	handler handler.Handler[Req, Res]
//}
//
//func NewStdContainer[Req any, Res any](
//	handler handler.Handler[Req, Res],
//) *StdContainer[Req, Res] {
//	return &StdContainer[Req, Res]{
//		handler: handler,
//	}
//}
//
//func (receiver *StdContainer[Req, Res]) SetHandler(handler handler.Handler[Req, Res]) {
//	receiver.handler = handler
//}
//
//func (receiver *StdContainer[Req, Res]) Handler() handler.Handler[Req, Res] {
//	return receiver.handler
//}
//
//func (receiver *StdContainer[Req, Res]) Handle(ctx context.Context, req Req, res Res) (Res, error) {
//	return receiver.handler(ctx, req, res)
//}
