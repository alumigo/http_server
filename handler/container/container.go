package container

import (
	"github.com/aeralia/http_server/handler"
)

// HandlerGetter is a generic interface combining HandlerSetter and Accessor for managing Handlers of type T.
type HandlerContainer[Req any] interface {
	HandlerSetter[Req]
	HandlerGetter[Req]
}

// HandlerSetter is a generic interface for mutating and setting a Get of a specified type T.
type HandlerSetter[Req any] interface {
	SetHandlerT(handler.Handler[Req])
}

// Accessor is a generic interface for accessing a Handler of a specified type T.
type HandlerGetter[Req any] interface {
	HandlerT() handler.Handler[Req]
	HandleT(Req) error
}
