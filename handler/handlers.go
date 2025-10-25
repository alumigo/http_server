package handler

import "context"

func Handlers2[Req any, Res any](handlers ...Handler[Req, Res]) Handler[Req, Res] {

	return func(ctx context.Context, req Req, res Res) (Res, error) {

		var err error
		for _, handler := range handlers {
			res, err = handler(ctx, req, res)
			if err != nil {
				return res, err
			}
		}

		return res, nil
	}
}

func Handlers[Req any, Res any](handlers []Handler[Req, Res]) Handler[Req, Res] {

	return func(ctx context.Context, req Req, res Res) (Res, error) {

		var err error
		for _, handler := range handlers {
			res, err = handler(ctx, req, res)
			if err != nil {
				return res, err
			}
		}

		return res, nil
	}
}

//func Test() {
//
//}
