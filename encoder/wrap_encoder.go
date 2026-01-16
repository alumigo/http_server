package encoder

import (
	"github.com/aeralia/errors/errors"
)

type WrapEncoderSubject[Req any] interface {
	ComposeEncoderT[Req]
}

type WrapEncoder[Req any] struct {
	ComposeEncoderT[Req]
}

func (this *WrapEncoder[Req]) Encode(p Parameter[any]) error {

	asserted, ok := p.Data.(Req)
	if !ok {
		return errors.NewTypeFromValue(*new(Parameter[Req]), p, nil)
	}

	return this.EncodeT(ParameterWithData(p, asserted))

}
