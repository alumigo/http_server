package encoder

import (
	"github.com/bytedance/sonic"
)

type JsonSonic[Body any] struct {
	ComposeContentTypeHeader[Body]
	*ComposeJson[Body]
	ComposeFromTyped[Body]
	ComposeStatusHeader[Body]

	sonic sonic.API
}

func NewJsonSonicDefault[Body any]() *JsonSonic[Body] {

	return NewJsonSonic[Body](
		sonic.ConfigFastest,
	)
}

func NewJsonSonic[Body any](
	Sonic sonic.API,
	options ...JsonOption[Body],
) *JsonSonic[Body] {

	instance := &JsonSonic[Body]{
		sonic: Sonic,
	}

	instance.ComposeFromTyped.Encoder = instance
	instance.ComposeJson = NewComposeJson[Body](options...)

	return instance
}

func (this *JsonSonic[Body]) Encode(
	param Parameter[Body],
) error {

	enc := this.sonic.NewEncoder(param.ResponseWriter)

	this.ComposeContentTypeHeader.Encode(param)
	this.ComposeStatusHeader.Encode(param)

	return enc.Encode(param.Response)

}
