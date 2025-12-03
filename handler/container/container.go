package container

import (
	"github.com/aeralia/http_server/handler"
)

// HandlerGetter is a generic interface combining HandlerSetter and Accessor for managing Handlers of type Req.
type HandlerContainer[Req any] interface {
	HandlerSetter[Req]
	HandlerGetter[Req]
}

// HandlerSetter is a generic interface for mutating and setting a Get of a specified type Req.
type HandlerSetter[Req any] interface {
	SetHandler(handler.Handler[Req])
}

// Accessor is a generic interface for accessing a Handler of a specified type Req.
type HandlerGetter[Req any] interface {
	Handler() handler.Handler[Req]
	Handle(Req) error
}
