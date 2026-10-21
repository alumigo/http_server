package response

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/response/errors"
)

type StandardConfig[Data any] struct {
	StatusCode int
	Body       function.Factory[Data]
	Encoders   encoder.Encoder[Data]
}

type Standard[Data any] struct {
	config     StandardConfig[Data]
	acceptable *encoder.Acceptable[Data]

	ComposeFromTyped[Data]
}

func NewStandardConfig[Data any](
	config StandardConfig[Data],
) Response[Data] {

	result := &Standard[Data]{
		config: config,
	}

	result.ComposeFromTyped = ComposeFromTyped[Data]{
		ComposeResponse: result,
	}

	result.SetEncoders(config.Encoders)

	return result
}

func NewStandard[Data any](
	status int,
	body function.Factory[Data],
	encoders encoder.Encoder[Data],
) Response[Data] {

	return NewStandardConfig(StandardConfig[Data]{
		StatusCode: status,
		Body:       body,
		Encoders:   encoders,
	})
}

func (this *Standard[Data]) SetEncoders(encoders encoder.Encoder[Data]) {

	this.config.Encoders = encoders
	this.acceptable = encoder.NewAcceptable[Data](encoders)
}

func (this *Standard[Data]) Encoders() encoder.Encoder[Data] {

	return this.config.Encoders
}

func (this *Standard[Data]) Body() Data {

	return this.config.Body()
}

func (this *Standard[Body]) Status() int {

	return this.config.StatusCode
}

func (this *Standard[Res]) Handle(
	r *http.Request,
) (*encoder.EncodersAcceptableMediaTypeResultT[Res], Res, error) {

	b := this.Body()

	encoderResult, err := this.acceptable.Get(r)
	if err != nil {
		return nil, b, err
	}

	if encoderResult == nil {
		return nil, b, errors.NewMediaTypeNotFoundFromRequestDecoders(r, this.EncoderAny())
	}

	return encoderResult, b, nil
}
