package handler

import (
	transactionHandler "github.com/alumigo/http_server/transaction/handler"
)

// type Handler[Req any, Res any, Err error] handler.Handler[*Parameter[Req, Res, Err]]
type Handler[Req any, Res any, Err error, Data any] func(*Parameter[Req, Res, Err, Data]) (bool, error)

type PS[Req any, Res any, Err error] = ParameterS[Req, Res, Err]
type ParamS[Req any, Res any, Err error] = ParameterS[Req, Res, Err]
type ParameterS[Req any, Res any, Err error] = Parameter[Req, Res, Err, any]

type P[Req any, Res any, Err error, Data any] = Parameter[Req, Res, Err, Data]
type Param[Req any, Res any, Err error, Data any] = Parameter[Req, Res, Err, Data]

type Parameter[Req any, Res any, Err error, Data any] struct {
	transactionHandler.Parameter[Req, Res, Data]
	Error Err
}
