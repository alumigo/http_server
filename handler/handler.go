package handler

import "context"

type Handler[Req any] func(Req) error

type Param[Req any, Res any] struct {
	Request  Req
	Response Res
	Context  context.Context
}

type ParamError[Req any, Res any, Err error] struct {
	Param[Req, Res]
	Error Err
}
