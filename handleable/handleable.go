package handleable

import (
	"context"
	"net/http"

	container3 "github.com/aeralia/errors/container"
	container2 "github.com/aeralia/http_server/request/container"
	"github.com/aeralia/http_server/response/container"
)

type Handleable interface {
	container.ResponseGetter[http.ResponseWriter]
	container2.RequestGetter[*http.Request]
}

type HandleableErrorGetter[Error error] interface {
	Handleable
	container3.ErrorGetter[Error]
}

type HandleableFn[Req any, Res any] interface {
	container.ResponseContainer[http.ResponseWriter]
	container2.RequestContainer[*http.Request]
	SetContext(context.Context)
	Context() context.Context
}
