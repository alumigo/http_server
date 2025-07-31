package handler_error

import (
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/response"
)

type ErrorHandler[Res any] interface {
	Handler() handler.Handler[error, Res]
	Response() response.Response[Res]
}
