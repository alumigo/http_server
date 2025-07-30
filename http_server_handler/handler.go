package http_server_handler

import "context"

type Handler[Req any, Res any] func(context.Context, Req, Res) (Res, error)
