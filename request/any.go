package request

import (
	"net/http"

	"github.com/aeralia/http_server/decoder"
	"github.com/samber/lo"
)

type Any[Req any] struct {
	Request[Req]
}

func NewAny[Req any](request Request[Req]) *Any[Req] {
	return &Any[Req]{
		Request: request,
	}
}

func (receiver Any[Req]) Body() any {

	return receiver.Request.Body()
}

func (receiver Any[Req]) Handle(req *http.Request) (any, error) {

	return receiver.Request.Handle(req)
}

func (receiver Any[Req]) Decoders() []decoder.Decoder[any] {

	return lo.Map(receiver.Request.Decoders(), func(item decoder.Decoder[Req], index int) decoder.Decoder[any] {
		return decoder.NewAny(item)
	})
}

func (receiver Any[Req]) Unwrap() any {

	return receiver.Request
}
