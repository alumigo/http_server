package container

import (
	"context"
	"github.com/aeralia/http_server/http_server_handler"
)

// HandlerGetter is a generic interface combining HandlerSetter and Accessor for managing Handlers of type Req.
type HandlerContainer[Req any, Res any] interface {
	HandlerSetter[Req, Res]
	HandlerGetter[Req, Res]
}

// HandlerSetter is a generic interface for mutating and setting a Get of a specified type Req.
type HandlerSetter[Req any, Res any] interface {
	SetHandler(http_server_handler.Handler[Req, Res])
}

// Accessor is a generic interface for accessing a Handler of a specified type Req.
type HandlerGetter[Req any, Res any] interface {
	Handler() http_server_handler.Handler[Req, Res]
	Handle(context.Context, Req, Res) (Res, error)
}
