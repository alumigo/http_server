package handlers

//import (
//	"context"
//
//	"github.com/aeralia/http_server/handler"
//)
//
//type Handlers[Req any, Res any] []handler.Handler[Req, Res]
//
//func (this Handlers[Req, Res]) Handle(ctx context.Context, req Req, res Res) (Res, error) {
//
//	var err error
//	for _, val := range this {
//		res, err = val(ctx, req, res)
//		if err != nil {
//			return res, err
//		}
//	}
//
//	return res, nil
//}
