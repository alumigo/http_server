package handler

import (
	"github.com/aeralia/http_server/handler"
	"github.com/samber/lo"
)

func Handlers[Req any, Res any](handlers ...Handler[Req, Res]) Handler[Req, Res] {

	return Handler[Req, Res](handler.Handlers[*Param[Req, Res]](lo.Map(handlers, func(item Handler[Req, Res], index int) handler.Handler[*Param[Req, Res]] {

		return handler.Handler[*Param[Req, Res]](item)

	})...))

}

//func Handlers[T any](handlers []Handler[T]) Handler[T] {
//
//	return func(req T) error {
//
//		var err error
//		for _, handler := range handlers {
//			err = handler(req)
//			if err != nil {
//				return err
//			}
//		}
//
//		return nil
//	}
//}

//func Test() {
//
//}
