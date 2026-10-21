package response

import (
	"net/http"

	"github.com/alumigo/http_server/encoder"
	"github.com/elnormous/contenttype"
)

type Response[Res any] interface {
	Status
	ComposeResponse[Res]
	ComposeResponseAny
}

type ResponseAny interface {
	Status
	ComposeResponseAny
}

type ComposeResponse[Res any] interface {
	Body() Res
	Encoders() encoder.Encoder[Res]
	Handle(*http.Request) (*encoder.EncodersAcceptableMediaTypeResultT[Res], Res, error)
}

type ComposeResponseAny interface {
	BodyAny() any
	EncoderAny() encoder.EncoderAny
	HandleAny(*http.Request) (*EncodersAcceptableMediaTypeResult, any, error)
}

type Status interface {
	Status() int
}

type EncodersAcceptableMediaTypeResult struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    encoder.EncoderAny
}
