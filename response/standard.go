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
	Encoders   encoder.EncoderT[Data]
}

type Standard[Data any] struct {
	config     StandardConfig[Data]
	acceptable *encoder.Acceptable[Data]

	ComposeFromTyped[Data]
}

func NewStandardConfig[Data any](
	config StandardConfig[Data],
) ResponseT[Data] {

	result := &Standard[Data]{
		config: config,
	}

	result.ComposeFromTyped = ComposeFromTyped[Data]{
		ComposeResponseT: result,
	}

	result.SetEncoders(config.Encoders)

	return result
}

func NewStandard[Data any](
	status int,
	body function.Factory[Data],
	encoders encoder.EncoderT[Data],
) ResponseT[Data] {

	return NewStandardConfig(StandardConfig[Data]{
		StatusCode: status,
		Body:       body,
		Encoders:   encoders,
	})
}

func (this *Standard[Data]) SetEncoders(encoders encoder.EncoderT[Data]) {

	this.config.Encoders = encoders
	this.acceptable = encoder.NewAcceptable[Data](encoders)
}

func (this *Standard[Data]) EncodersT() encoder.EncoderT[Data] {

	return this.config.Encoders
}

func (this *Standard[Data]) BodyT() Data {

	return this.config.Body()
}

func (this *Standard[Body]) Status() int {

	return this.config.StatusCode
}

func (this *Standard[Res]) HandleT(
	r *http.Request,
) (*encoder.EncodersAcceptableMediaTypeResultT[Res], Res, error) {

	b := this.BodyT()

	encoderResult, err := this.acceptable.Get(r)
	if err != nil {
		return nil, b, err
	}

	if encoderResult == nil {
		return nil, b, errors.NewMediaTypeNotFoundFromRequestDecoders(r, this.Encoders())
	}

	return encoderResult, b, nil
}
