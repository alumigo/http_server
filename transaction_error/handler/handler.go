package handler

import (
	"github.com/aeralia/http_server/handler"
	thandler "github.com/aeralia/http_server/transaction/handler"
)

type Handler[Req any, Res any, Err error] handler.Handler[*Param[Req, Res, Err]]

type Param[Req any, Res any, Err error] struct {
	thandler.Param[Req, Res]
	Error Err
}
