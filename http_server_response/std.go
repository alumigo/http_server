package http_server_response

import (
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/http_server_encoder"
	"github.com/aeralia/http_server/http_server_response/errors"
	"net/http"
)

type StdOption[Data any] struct {
	StatusCode int
	Body       factory.Factory[Data]
	Encoders   []http_server_encoder.Encoder[Data]
	Errors     []error
}

type Std[Data any] struct {
	option     StdOption[Data]
	acceptable *http_server_encoder.Acceptable[Data]
}

func NewStd[Data any](
	option StdOption[Data],
) Response[Data] {

	result := &Std[Data]{
		option: option,
	}

	result.SetEncoders(option.Encoders)

	return result
}

func NewStdParam[Data any](
	status int,
	body factory.Factory[Data],
	encoders []http_server_encoder.Encoder[Data],
	errors []error,
) Response[Data] {

	return NewStd(StdOption[Data]{
		StatusCode: status,
		Body:       body,
		Encoders:   encoders,
		Errors:     errors,
	})
}

func (receiver *Std[Data]) Errors() []error {

	return receiver.option.Errors
}

func (receiver *Std[Data]) SetEncoders(encoders []http_server_encoder.Encoder[Data]) {

	receiver.option.Encoders = encoders
	receiver.acceptable = http_server_encoder.NewAcceptable[Data](encoders)
}
func (receiver *Std[Data]) Encoders() []http_server_encoder.Encoder[Data] {

	return receiver.option.Encoders
}

func (receiver *Std[Data]) Body() Data {

	return receiver.option.Body.New()
}

func (receiver *Std[Body]) Status() int {

	return receiver.option.StatusCode
}

func (receiver *Std[Res]) Handle(
	r *http.Request,
) (*http_server_encoder.EncodersAcceptableMediaTypeResult[Res], Res, error) {

	body := receiver.Body()

	encoderResult, err := receiver.acceptable.Get(r)
	if err != nil {
		return nil, body, err
	}

	if encoderResult == nil {
		return nil, body, errors.NewMediaTypeNotFoundFromRequestDecoders(r, receiver.Encoders())
	}

	return encoderResult, body, nil
}
