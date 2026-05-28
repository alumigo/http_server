package encoder

import (
	"github.com/bytedance/sonic"
)

type JsonSonic[Body any] struct {
	sonic sonic.API

	WrapEncoder[Body]
	*ComposeJson[Body]
}

func NewJsonSonicDefault[Body any]() *JsonSonic[Body] {

	return NewJsonSonic[Body](
		sonic.ConfigFastest,
	)
}

func NewJsonSonic[Body any](
	Sonic sonic.API,
	options ...JsonOpt[Body],

) *JsonSonic[Body] {

	instance := &JsonSonic[Body]{
		sonic: Sonic,
	}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	instance.ComposeJson = NewComposeJson[Body](options...)

	return instance
}

func (receiver *JsonSonic[Body]) EncodeT(
	param Parameter[Body],
) error {

	// TODO ADD context handling
	param.Writer.Header().Set("Content-Type", param.ContentType.String())

	enc := receiver.sonic.NewEncoder(param.Writer)
	return enc.Encode(param.Data)

}
