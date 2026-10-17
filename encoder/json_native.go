package encoder

import (
	"github.com/goccy/go-json"
)

type JsonNative[Body any] struct {
	EncodeOption []json.EncodeOptionFunc

	*ComposeJson[Body]
	ComposeFromTyped[Body]
	ComposeIterateSelf[Body]
	ComposeIterateFromTyped[Body]
}

func NewJsonNative[Body any](
	options ...JsonOption[Body],
) *JsonNative[Body] {

	instance := &JsonNative[Body]{}

	instance.ComposeFromTyped.EncoderT = instance
	instance.ComposeIterateSelf.EncoderT = instance
	instance.ComposeIterateFromTyped.EncoderT = instance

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
