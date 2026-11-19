package encoder

//
//import (
//	"github.com/alumigo/http_server/component"
//	"github.com/elnormous/contenttype"
//)
//
//type Encoders[Type any] []Encoder[Type]
//
//func (this Encoders[Type]) Components() []component.Component {
//
//	results := make([]component.Component, 0, len(this))
//
//	for _, item := range this {
//		results = append(results, item.Components()...)
//	}
//
//	return results
//}
//
//func (this Encoders[Type]) ContentTypes() []contenttype.MediaType {
//
//	result := make([]contenttype.MediaType, 0, len(this))
//
//	for _, encoder := range this {
//
//		result = append(result, encoder.ContentTypes()...)
//	}
//
//	return result
//}
//
//func (this Encoders[Target]) Encode(parameter Parameter[Target]) error {
//
//	for _, value := range this {
//
//		err := value.Encode(parameter)
//		if err != nil {
//			return err
//		}
//	}
//	return nil
//
//}
//func (this Encoders[Target]) EncodeAny(parameter Parameter[any]) error {
//
//	for _, value := range this {
//
//		err := value.EncodeAny(parameter)
//		if err != nil {
//			return err
//		}
//	}
//	return nil
//
//}
//
//func (this Encoders[Target]) IterateAny(yield func(EncoderAny) bool) {
//
//	this.Iterate(func(e Encoder[Target]) bool {
//		return yield(e)
//	})
//}
//
//func (this Encoders[Target]) Iterate(yield func(Encoder[Target]) bool) {
//
//	for _, value := range this {
//
//		for value2 := range value.Iterate {
//
//			if !yield(value2) {
//				return
//			}
//		}
//	}
//}
