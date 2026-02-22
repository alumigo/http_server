package handler

import (
	"context"

	"github.com/aeralia/http_server/handler"
)

type Handler[Req any, Res any] handler.Handler[*Param[Req, Res]]

type Param[Req any, Res any] struct {
	Request  Req
	Response Res
	Context  context.Context
}
