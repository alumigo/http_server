package parsed

import (
	"github.com/aeralia/http_server/decoder/types"
	accessor "github.com/aeralia/value/value"
	"net/http"
)

type Result struct {
	Request *http.Request
	Data    accessor.Value
	Types   types.Type
}

func NewResult(
	request *http.Request,
	data accessor.Value,
	types types.Type,
) Result {

	return Result{
		Request: request,
		Data:    data,
		Types:   types,
	}
}
