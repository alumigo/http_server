package handleable

import (
	container3 "github.com/aeralia/errors/errors_container"
	container2 "github.com/aeralia/http_server/http_server_request/container"
	"github.com/aeralia/http_server/http_server_response/container"
	"net/http"
)

type Handleable interface {
	container.ResponseGetter[http.ResponseWriter]
	container2.RequestGetter[*http.Request]
}

type HandleableErrorGetter[Error error] interface {
	Handleable
	container3.ErrorGetter[Error]
}
