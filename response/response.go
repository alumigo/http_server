package response

import (
	"net/http"

	"github.com/aeralia/http_server/encoder"
	"github.com/elnormous/contenttype"
)

type ResponseT[Res any] interface {
	Status
	ComposeResponseT[Res]
	ComposeResponse
}

type Response interface {
	Status
	ComposeResponse
}

type ComposeResponseT[Res any] interface {
	BodyT() Res
	EncodersT() []encoder.EncoderT[Res]
	HandleT(*http.Request) (*encoder.EncodersAcceptableMediaTypeResultT[Res], Res, error)
}

type ComposeResponse interface {
	Body() any
	Encoders() []encoder.Encoder
	Handle(*http.Request) (*EncodersAcceptableMediaTypeResult, any, error)
}

type Status interface {
	Status() int
}

type EncodersAcceptableMediaTypeResult struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    []encoder.Encoder
}
