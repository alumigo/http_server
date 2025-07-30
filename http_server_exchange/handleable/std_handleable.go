package handleable

import (
	container2 "github.com/aeralia/http_server/http_server_request/container"
	"github.com/aeralia/http_server/http_server_response/container"
	"net/http"
)

type StdHandleable struct {
	container.ResponseContainer[http.ResponseWriter]
	container2.RequestContainer[*http.Request]
}

func NewStdHandleable(
	response http.ResponseWriter,
	request *http.Request,
) *StdHandleable {
	return &StdHandleable{
		ResponseContainer: container.NewStdResponseContainer(response),
		RequestContainer:  container2.NewStdRequestContainer(request),
	}
}
