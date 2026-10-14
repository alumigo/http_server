package response

import (
	"net/http"

	"github.com/alumigo/http_server/encoder"
)

type ComposeFromTyped[Req any] struct {
	ComposeResponseT[Req]
}

func (this *ComposeFromTyped[Req]) Body() any {

	return this.BodyT()
}

func (this *ComposeFromTyped[Req]) Encoders() encoder.Encoder {

	//return encoder.ToEncoders(this.EncodersT())
	return this.EncodersT()
}

func (this *ComposeFromTyped[Req]) Handle(req *http.Request) (*EncodersAcceptableMediaTypeResult, any, error) {

	result, data, err := this.HandleT(req)
	if err != nil {
		return nil, result, err
	}

	return &EncodersAcceptableMediaTypeResult{
		MediaType:  result.MediaType,
		Parameters: result.Parameters,
		Encoder:    result.Encoder,
		//Encoder: lo.Map(result.Encoder, func(item encoder.EncoderT[Req], index int) encoder.Encoder {
		//	return item
		//}),
	}, data, nil
}
