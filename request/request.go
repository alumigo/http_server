package request

import (
	"net/http"

	"github.com/aeralia/http_server/decoder"
)

type Request[Req any] interface {
	Base
	Handler[Req]
}

type Handler[Req any] interface {
	Body() Req
	Decoders() []decoder.Decoder[Req]
	Handle(*http.Request) (Req, error)
}

type Base interface {
	Method() string
	Path() string
}

type RequestError[Req error] interface {
	Decoders() []decoder.Decoder[Req]
	Handle(Req, *http.Request) (Req, error)
}

//type Path interface {
//	Path() string
//}
//type Method interface {
//	Method() string
//}
