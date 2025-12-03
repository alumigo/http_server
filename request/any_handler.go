package request

import (
	"net/http"

	"github.com/aeralia/http_server/decoder"
	"github.com/samber/lo"
)

type AnyHandler[Req any] struct {
	Handler[Req]
}

func NewAnyHandler[Req any](request Handler[Req]) *AnyHandler[Req] {
	return &AnyHandler[Req]{
		Handler: request,
	}
}

func (receiver AnyHandler[Req]) Body() any {

	return receiver.Handler.Body()
}

func (receiver AnyHandler[Req]) Handle(req *http.Request) (any, error) {

	return receiver.Handler.Handle(req)
}

func (receiver AnyHandler[Req]) Decoders() []decoder.Decoder[any] {

	return lo.Map(receiver.Handler.Decoders(), func(item decoder.Decoder[Req], index int) decoder.Decoder[any] {
		return decoder.NewAny(item)
	})
}

func (receiver AnyHandler[Req]) Unwrap() any {

	return receiver.Handler
}
