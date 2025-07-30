package http_server_response

import (
	"github.com/aeralia/http_server/http_server_encoder"
	"github.com/samber/lo"
	"net/http"
)

type Any[Req any] struct {
	Response[Req]
}

func NewAny[Req any](res Response[Req]) *Any[Req] {
	return &Any[Req]{
		Response: res,
	}
}

func (receiver Any[Req]) Body() any {

	return receiver.Response.Body()
}

func (receiver Any[Req]) Handle(req *http.Request) (*http_server_encoder.EncodersAcceptableMediaTypeResult[any], any, error) {

	enc, b, err := receiver.Response.Handle(req)
	if err != nil {
		return nil, b, err
	}

	result := &http_server_encoder.EncodersAcceptableMediaTypeResult[any]{
		MediaType:  enc.MediaType,
		Parameters: enc.Parameters,
		Encoder:    http_server_encoder.NewAny(enc.Encoder),
	}

	return result, b, err
}

func (receiver Any[Req]) Encoders() []http_server_encoder.Encoder[any] {

	return lo.Map(receiver.Response.Encoders(), func(item http_server_encoder.Encoder[Req], index int) http_server_encoder.Encoder[any] {
		return http_server_encoder.NewAny(item)
	})
}

func (receiver Any[Req]) Unwrap() any {

	return receiver.Response
}

//func (receiver Any[Req]) Unwrap(a errorx.Unwrapper) Base {
//
//	return receiver.Request
//}
