package request

import (
	"net/http"

	"github.com/alumigo/http_server/decoder"
)

type RequestT[Req any] interface {
	Request
	HandlerT[Req]
	EndPoint
}
type Request interface {
	Handler
	EndPoint
}

type HandlerT[Req any] interface {
	Handler
	ComposeHandlerT[Req]
}

type ComposeHandlerT[Req any] interface {
	BodyT() Req
	DecoderT() decoder.DecoderT[Req]
	HandleT(*http.Request) (Req, error)
}

type Handler interface {
	Body() any
	Decoder() decoder.Decoder
	Handle(*http.Request) (any, error)
}

type EndPoint interface {
	Method() string
	Path() string
}
