package encoder

import "github.com/alumigo/errors"

type ComposeFromTyped[Type any] struct {
	EncoderT interface {
		EncodeT(Parameter[Type]) error
	}
}

func (this *ComposeFromTyped[Req]) Encode(p Parameter[any]) error {

	asserted, ok := p.Data.(Req)
	if !ok {
		return errors.NewTypeFromValue(*new(Parameter[Req]), p)
	}

	return this.EncoderT.EncodeT(ParameterWithData(p, asserted))

}
