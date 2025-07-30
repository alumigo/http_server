package http_server_response

import (
	"github.com/aeralia/http_server/http_server_encoder"
	"net/http"
)

type Response[Res any] interface {
	Status
	Body() Res
	Encoders() []http_server_encoder.Encoder[Res]
	Handle(*http.Request) (*http_server_encoder.EncodersAcceptableMediaTypeResult[Res], Res, error)
}

type Status interface {
	Status() int
}
