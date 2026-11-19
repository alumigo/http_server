package encoder

//
//import (
//	"github.com/alumigo/http_server/component"
//	"github.com/elnormous/contenttype"
//)
//
//type HeaderBody[Type any] struct {
//	Header Encoder[Type]
//	Body   Encoder[Type]
//
//	ComposeFromTyped[Type]
//	ComposeIterateFromTyped[Type]
//}
//
//func NewHeaderBody[Type any](
//	header Encoder[Type],
//	body Encoder[Type],
//) *HeaderBody[Type] {
//
//	instance := &HeaderBody[Type]{
//		Header: header,
//		Body:   body,
//	}
//	instance.ComposeFromTyped.Encoder = instance
//	instance.ComposeIterateFromTyped.Encoder = instance
//
//	return instance
//}
//
//func (receiver *HeaderBody[Data]) Components() []component.Component {
//
//	result := []component.Component{}
//
//	if receiver.Header != nil {
//		result = append(result, receiver.Header.Components()...)
//	}
//	if receiver.Body != nil {
//		result = append(result, receiver.Body.Components()...)
//	}
//
//	return result
//}
//
//func (receiver *HeaderBody[Data]) ContentTypes() []contenttype.MediaType {
//
//	result := []contenttype.MediaType{}
//
//	if receiver.Header != nil {
//		result = append(result, receiver.Header.ContentTypes()...)
//	}
//	if receiver.Body != nil {
//		result = append(result, receiver.Body.ContentTypes()...)
//	}
//
//	return result
//}
//
//func (this *HeaderBody[Target]) Iterate(yield func(Encoder[Target]) bool) {
//
//	if this.Header != nil {
//		this.Header.Iterate(yield)
//	}
//	if this.Body != nil {
//		this.Body.Iterate(yield)
//	}
//}
//
//func (receiver *HeaderBody[Data]) Encode(
//	parameter Parameter[Data],
//) error {
//
//	if receiver.Header != nil {
//
//		err := receiver.Header.Encode(parameter)
//		if err != nil {
//			return err
//		}
//	}
//
//	if receiver.Body != nil {
//
//		err := receiver.Body.Encode(parameter)
//		if err != nil {
//			return err
//		}
//	}
//
//	return nil
//
//}
