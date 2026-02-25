package decoder

//
//import (
//	"net/http"
//
//	"github.com/aeralia/errors/errors"
//)
//
//type Any[Target any] struct {
//	DecoderT[Target]
//}
//
//func NewAny[Target any](
//	TransformerDecoder DecoderT[Target],
//) *Any[Target] {
//
//	return &Any[Target]{
//		DecoderT: TransformerDecoder,
//	}
//}
//
//func (this *Any[Target]) Unwrap() any {
//
//	return this.DecoderT
//}
//
//func (this *Any[Target]) Initialize(a any) error {
//
//	asserted, ok := a.(Target)
//	if !ok {
//		return errors.NewTypeFromValue(*new(Target), a, nil)
//	}
//
//	return this.Initialize(asserted)
//
//}
//
//func (this *Any[Target]) DecodeT(r *http.Request, a any) (any, error) {
//
//	asserted, ok := a.(Target)
//	if !ok {
//		return asserted, errors.NewTypeFromValue(*new(Target), a, nil)
//	}
//
//	return this.DecoderT.DecodeT(r, asserted)
//
//}
