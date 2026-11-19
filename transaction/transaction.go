package transaction

import (
	"net/http"

	"github.com/alumigo/http_server/decoder"
	"github.com/alumigo/http_server/encoder"
)

type Transaction[Req any, Res any] interface {
	Request[Req]
	Response[Res]
	TransactionAny
}

type Request[Req any] interface {
	Decoder() []decoder.Decoder[Req]
	Request() Req
}

type Response[Res any] interface {
	Encoder() []encoder.Encoder[Res]
	Response() Res
}

type TransactionAny interface {
	Status
	Method
	Path
	RequestAny
	ResponseAny
	Handle(*http.Request, http.ResponseWriter) error
}

type RequestAny interface {
	DecoderAny() []decoder.DecoderAny
	RequestAny() any
}

type ResponseAny interface {
	EncoderAny() []encoder.EncoderAny
	ResponseAny() any
}

type Path interface {
	Path() string
}

type Method interface {
	Method() string
}

type Status interface {
	Status() int
}
