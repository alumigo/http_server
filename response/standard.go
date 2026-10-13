package response

import (
	"net/http"

	"github.com/alumigo/function"
	"github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/response/errors"
)

type StandardParam[Data any] struct {
	StatusCode int
	Body       function.Factory[Data]
	Encoders   []encoder.EncoderT[Data]
}

type Standard[Data any] struct {
	option     StandardParam[Data]
	acceptable *encoder.Acceptable[Data]

	ComposeFromTyped[Data]
}

func NewStandard[Data any](
	option StandardParam[Data],
) ResponseT[Data] {

	result := &Standard[Data]{
		option: option,
	}

	result.ComposeFromTyped = ComposeFromTyped[Data]{
		ComposeResponseT: result,
	}

	result.SetEncoders(option.Encoders)

	return result
}

func NewDefaultParam[Data any](
	status int,
	body function.Factory[Data],
	encoders ...encoder.EncoderT[Data],
) ResponseT[Data] {

	return NewStandard(StandardParam[Data]{
		StatusCode: status,
		Body:       body,
		Encoders:   encoders,
	})
}

func (this *Standard[Data]) SetEncoders(encoders []encoder.EncoderT[Data]) {

	this.option.Encoders = encoders
	this.acceptable = encoder.NewAcceptable[Data](encoders)
}

func (this *Standard[Data]) EncodersT() []encoder.EncoderT[Data] {

	return this.option.Encoders
}

func (this *Standard[Data]) BodyT() Data {

	return this.option.Body()
}

func (this *Standard[Body]) Status() int {

	return this.option.StatusCode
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
