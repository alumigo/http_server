package handler

import (
	transactionHandler "github.com/alumigo/http_server/transaction/handler"
)

// type Handler[Req any, Res any, Err error] handler.Handler[*Param[Req, Res, Err]]
type Handler[Req any, Res any, Err error] func(*Param[Req, Res, Err]) (bool, error)

type Param[Req any, Res any, Err error] struct {
	transactionHandler.Param[Req, Res]
	Error Err
}
