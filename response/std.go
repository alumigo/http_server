package response

import (
	"net/http"

	"github.com/aeralia/function/function"
	"github.com/aeralia/http_server/encoder"
	"github.com/aeralia/http_server/response/errors"
)

type StdOption[Data any] struct {
	StatusCode int
	Body       function.Factory[Data]
	Encoders   []encoder.EncoderT[Data]
}

type Std[Data any] struct {
	option     StdOption[Data]
	acceptable *encoder.Acceptable[Data]

	WrapResponse[Data]
}

func NewStd[Data any](
	option StdOption[Data],
) ResponseT[Data] {

	result := &Std[Data]{
		option: option,
	}

	result.WrapResponse = WrapResponse[Data]{
		ComposeResponseT: result,
	}

	result.SetEncoders(option.Encoders)

	return result
}

func NewStdParam[Data any](
	status int,
	body function.Factory[Data],
	encoders ...encoder.EncoderT[Data],
) ResponseT[Data] {

	return NewStd(StdOption[Data]{
		StatusCode: status,
		Body:       body,
		Encoders:   encoders,
	})
}

func (this *Std[Data]) SetEncoders(encoders []encoder.EncoderT[Data]) {

	this.option.Encoders = encoders
	this.acceptable = encoder.NewAcceptable[Data](encoders)
}
func (this *Std[Data]) EncodersT() []encoder.EncoderT[Data] {

	return this.option.Encoders
}

func (this *Std[Data]) BodyT() Data {

	return this.option.Body()
}

func (this *Std[Body]) Status() int {

	return this.option.StatusCode
}

func (this *Std[Res]) HandleT(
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
