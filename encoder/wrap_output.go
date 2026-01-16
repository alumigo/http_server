package encoder

import (
	"github.com/aeralia/factory/factory"
	"github.com/aeralia/http_server/io"
)

type WrapOutput[Data any] struct {
	EncoderT[io.Output[Data]]
}

func NewWrapOutput[Data any](
	encoder EncoderT[io.Output[Data]],
) *WrapOutput[Data] {

	return &WrapOutput[Data]{
		EncoderT: encoder,
	}
}

func (receiver *WrapOutput[Data]) EncodeT(
	parameter Parameter[Data],
) error {

	wrapped := ParameterWithData[Data, io.Output[Data]](parameter, factory.NewInOutWithInitial(parameter.Data))

	return receiver.EncoderT.EncodeT(wrapped)

}
