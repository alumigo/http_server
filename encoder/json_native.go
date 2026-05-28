package encoder

import (
	"github.com/goccy/go-json"
)

type JsonNative[Body any] struct {
	EncodeOption []json.EncodeOptionFunc

	*ComposeJson[Body]

	WrapEncoder[Body]
}

func NewJsonNative[Body any](
	options ...JsonOpt[Body],
) *JsonNative[Body] {

	instance := &JsonNative[Body]{}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	instance.ComposeJson = NewComposeJson[Body](options...)

	return instance
}

func (receiver *JsonNative[Body]) EncodeT(
	parameter Parameter[Body],
) error {

	parameter.Writer.Header().Set("content-type", parameter.ContentType.String())

	encoder := json.NewEncoder(parameter.Writer)
	return encoder.EncodeContext(parameter.Context, parameter.Data, receiver.EncodeOption...)

}
