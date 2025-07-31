package http_server_handleable

import (
	container3 "github.com/aeralia/errors/errors/container"
	container2 "github.com/aeralia/http_server/request/container"
	"github.com/aeralia/http_server/response/container"
	"net/http"
)

type Handleable interface {
	http_server_response_container.ResponseGetter[http.ResponseWriter]
	container2.RequestGetter[*http.Request]
}

type HandleableErrorGetter[Error error] interface {
	Handleable
	container3.ErrorGetter[Error]
}
