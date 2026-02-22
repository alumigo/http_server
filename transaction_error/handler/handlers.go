package handler

import (
	"github.com/aeralia/http_server/handler"
	"github.com/samber/lo"
)

func Handlers[Req any, Res any, Err error](handlers ...Handler[Req, Res, Err]) Handler[Req, Res, Err] {

	return Handler[Req, Res, Err](handler.Handlers[*Param[Req, Res, Err]](lo.Map(handlers, func(item Handler[Req, Res, Err], index int) handler.Handler[*Param[Req, Res, Err]] {

		return handler.Handler[*Param[Req, Res, Err]](item)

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
