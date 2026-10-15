package request

import (
	"net/http"

	"github.com/alumigo/http_server/decoder"
)

type RequestT[Req any] interface {
	Request
	//Base
	HandlerT[Req]
	EndPoint
}
type Request interface {
	//Base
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

//type RequestErrorT[Req error] interface {
//	Decoders() []decoder.DecoderT[Req]
//	Handle(Req, *http.Request) (Req, error)
//}

//type Path interface {
//	Path() string
//}
//type Method interface {
//	Method() string
//}
