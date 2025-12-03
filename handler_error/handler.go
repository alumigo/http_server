package handler_error

import "context"

type Handler[Err error, Req any, Res any] func(context.Context, Err, Req, Res) (Res, error)
