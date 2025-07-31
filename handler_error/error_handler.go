package http_server_handler_error

import (
	"github.com/aeralia/http_server/handler"
	"github.com/aeralia/http_server/response"
)

type ErrorHandler[Res any] interface {
	Handler() http_server_handler.Handler[error, Res]
	Response() http_server_response.Response[Res]
}
