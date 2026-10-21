package response

import (
	"net/http"

	"github.com/alumigo/http_server/encoder"
)

type ComposeFromTyped[Req any] struct {
	ComposeResponse[Req]
}

func (this *ComposeFromTyped[Req]) BodyAny() any {

	return this.Body()
}

func (this *ComposeFromTyped[Req]) EncoderAny() encoder.EncoderAny {

	//return encoder.ToEncoders(this.EncodersT())
	return this.Encoders()
}

func (this *ComposeFromTyped[Req]) HandleAny(req *http.Request) (*EncodersAcceptableMediaTypeResult, any, error) {

	result, data, err := this.Handle(req)
	if err != nil {
		return nil, result, err
	}

	return &EncodersAcceptableMediaTypeResult{
		MediaType:  result.MediaType,
		Parameters: result.Parameters,
		Encoder:    result.Encoder,
	}, data, nil
}
