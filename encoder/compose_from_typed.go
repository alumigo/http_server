package encoder

import "github.com/alumigo/errors"

type ComposeFromTyped[Type any] struct {
	Encoder interface {
		Encode(Parameter[Type]) error
	}
}

func (this *ComposeFromTyped[Req]) EncodeAny(p Parameter[any]) error {

	asserted, ok := p.Data.(Req)
	if !ok {
		return errors.NewTypeFromValue(*new(Parameter[Req]), p)
	}

	return this.Encoder.Encode(ParameterWithData(p, asserted))

}
