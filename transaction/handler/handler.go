package handler

import (
	"context"
)

// type Handler[Req any, Res any] handler.Handler[*Param[Req, Res]]
type Handler[Req any, Res any] func(*Param[Req, Res]) error //handler.Handler[*Param[Req, Res]]

type Param[Req any, Res any] struct {
	Request  Req
	Response Res
	Context  context.Context
}
