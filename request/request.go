package request

import (
	"net/http"

	"github.com/aeralia/http_server/decoder"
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
	DecodersT() []decoder.DecoderT[Req]
	HandleT(*http.Request) (Req, error)
}

type Handler interface {
	Body() any
	Decoders() []decoder.Decoder
	Handle(*http.Request) (any, error)
}

//type Handler interface {
//	BodyT() any
//	DecodersT() []decoder.DecoderT[Req]
//	HandleT(*http.RequestT) (Req, error)
//}

type EndPoint interface {
	Method() string
	Path() string
}

type RequestErrorT[Req error] interface {
	Decoders() []decoder.DecoderT[Req]
	Handle(Req, *http.Request) (Req, error)
}

//type Path interface {
//	Path() string
//}
//type Method interface {
//	Method() string
//}
