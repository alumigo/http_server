package encoder

//
//import (
//	"github.com/aeralia/errors/errors"
//)
//
//type Any[Target any] struct {
//	EncoderT[Target]
//}
//
//func NewAny[Target any](
//	encoder EncoderT[Target],
//) *Any[Target] {
//
//	return &Any[Target]{
//		EncoderT: encoder,
//	}
//}
//
//func (this *Any[Target]) EncodeT(p Parameter[any]) error {
//
//	asserted, ok := p.Data.(Target)
//	if !ok {
//		return errors.NewTypeFromValue(*new(Parameter[Target]), p, nil)
//	}
//
//	return this.EncoderT.EncodeT(ParameterWithData(p, asserted))
//
//}
//
//func (this *Any[Target]) Unwrap() any {
//
//	return this.EncoderT
//}
