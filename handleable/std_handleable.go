package http_server_handleable

import (
	container2 "github.com/aeralia/http_server/request/container"
	"github.com/aeralia/http_server/response/container"
	"net/http"
)

type StdHandleable struct {
	http_server_response_container.ResponseContainer[http.ResponseWriter]
	container2.RequestContainer[*http.Request]
}

func NewStdHandleable(
	response http.ResponseWriter,
	request *http.Request,
) *StdHandleable {
	return &StdHandleable{
		ResponseContainer: http_server_response_container.NewStdResponseContainer(response),
		RequestContainer:  container2.NewStdRequestContainer(request),
	}
}
