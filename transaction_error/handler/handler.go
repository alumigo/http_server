package handler

import (
	thandler "github.com/aeralia/http_server/transaction/handler"
)

// type Handler[Req any, Res any, Err error] handler.Handler[*Param[Req, Res, Err]]
type Handler[Req any, Res any, Err error] func(*Param[Req, Res, Err]) error

type Param[Req any, Res any, Err error] struct {
	thandler.Param[Req, Res]
	Error Err
}
