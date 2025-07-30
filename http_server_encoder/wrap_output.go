package http_server_encoder

import (
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/io"
)

type WrapOutput[Data any] struct {
	Encoder[io.Output[Data]]
}

func NewWrapOutput[Data any](
	encoder Encoder[io.Output[Data]],
) *WrapOutput[Data] {

	return &WrapOutput[Data]{
		Encoder: encoder,
	}
}

func (receiver *WrapOutput[Data]) Encode(
	parameter Parameter[Data],
) error {

	wrapped := ParameterWithData[Data, io.Output[Data]](parameter, factory.NewInOutWithInitial(parameter.Data))

	return receiver.Encoder.Encode(wrapped)

}
