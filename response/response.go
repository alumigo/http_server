package response

import (
	"github.com/aeralia/http_server/encoder"
	"net/http"
)

type Response[Res any] interface {
	Status
	Body() Res
	Encoders() []encoder.Encoder[Res]
	Handle(*http.Request) (*encoder.EncodersAcceptableMediaTypeResult[Res], Res, error)
}

type Status interface {
	Status() int
}
