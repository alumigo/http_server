package encoder

import (
	"github.com/goccy/go-json"
)

type JsonNative[Body any] struct {
	*ComposeJson[Body]
	ComposeFromTyped[Body]
	ComposeContentTypeHeader[Body]
	ComposeStatusHeader[Body]

	EncodeOption []json.EncodeOptionFunc
}

func NewJsonNative[Body any](
	options ...JsonOption[Body],
) *JsonNative[Body] {

	instance := &JsonNative[Body]{}

	instance.ComposeFromTyped.Encoder = instance

	instance.ComposeJson = NewComposeJson[Body](options...)
	return instance
}

func (this *JsonNative[Body]) Encode(
	parameter Parameter[Body],
) error {

	encoder := json.NewEncoder(parameter.ResponseWriter)

	this.ComposeContentTypeHeader.Encode(parameter)
	this.ComposeStatusHeader.Encode(parameter)

	return encoder.EncodeContext(parameter.HttpRequest.Context(), parameter.Response, this.EncodeOption...)

}
