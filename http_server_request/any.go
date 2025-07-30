package http_server_request

import (
	"github.com/aeralia/http_server/http_server_decoder"
	"github.com/samber/lo"
	"net/http"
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

func (receiver Any[Req]) Decoders() []http_server_decoder.Decoder[any] {

	return lo.Map(receiver.Request.Decoders(), func(item http_server_decoder.Decoder[Req], index int) http_server_decoder.Decoder[any] {
		return http_server_decoder.NewAny(item)
	})
}

func (receiver Any[Req]) Unwrap() any {

	return receiver.Request
}
