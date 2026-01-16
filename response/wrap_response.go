package response

import (
	"net/http"

	"github.com/aeralia/http_server/encoder"
)

type WrapResponse[Req any] struct {
	ComposeResponseT[Req]
}

func (this *WrapResponse[Req]) Body() any {

	return this.BodyT()
}

func (this *WrapResponse[Req]) Encoders() []encoder.Encoder {

	return encoder.ToEncoders(this.EncodersT())
}

func (this *WrapResponse[Req]) Handle(req *http.Request) (*encoder.EncodersAcceptableMediaTypeResult, any, error) {

	result, data, err := this.HandleT(req)
	if err != nil {
		return nil, result, err
	}

	return &encoder.EncodersAcceptableMediaTypeResult{
		MediaType:  result.MediaType,
		Parameters: result.Parameters,
		Encoder:    result.Encoder,
	}, data, nil
}
