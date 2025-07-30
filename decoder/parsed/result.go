package parsed

import (
	"github.com/aeralia/http_server/http_server_source"
	accessor "github.com/aeralia/value/value"
	"net/http"
)

type Result struct {
	Request *http.Request
	Data    accessor.Get
	Types   http_server_source.Source
}

func NewResult(
	request *http.Request,
	data accessor.Get,
	types http_server_source.Source,
) Result {

	return Result{
		Request: request,
		Data:    data,
		Types:   types,
	}
}
