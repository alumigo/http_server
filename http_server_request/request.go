package http_server_request

import (
	"github.com/aeralia/http_server/http_server_decoder"
	"net/http"
)

type Request[Req any] interface {
	Base
	Body() Req
	Decoders() []http_server_decoder.Decoder[Req]
	Handle(*http.Request) (Req, error)
}

type Base interface {
	Method() string
	Path() string
}

type RequestError[Req error] interface {
	Decoders() []http_server_decoder.Decoder[Req]
	Handle(Req, *http.Request) (Req, error)
}

//type Path interface {
//	Path() string
//}
//type Method interface {
//	Method() string
//}
