package encoder

//
//import (
//	"net/http"
//
//	"github.com/aeralia/content_type/content_types"
//	"github.com/aeralia/http_server/component"
//)
//
//type Status[Type any] struct {
//	content_types.All
//}
//
//func NewStatus[Type any]() *Status[Type] {
//
//	// TODO REMOVE
//	var temp EncoderT[Type]
//	temp = &Status[Type]{}
//	_ = temp
//
//	return &Status[Type]{}
//}
//
//func (receiver *Status[Type]) Component() component.Component {
//
//	return component.Status
//}
//
//func (receiver *Status[Type]) Encode(p Parameter[any]) error {
//
//	p.Writer.WriteHeader(p.StatusCode)
//	return nil
//}
//
//func (receiver *Status[Type]) EncodeT(p Parameter[Type]) error {
//
//	p.Writer.WriteHeader(p.StatusCode)
//	return nil
//}
//
////func (receiver *Status[Type]) Encode(writer http.ResponseWriter, response Parameter[Type]) error {
////
////	writer.WriteHeader(response.StatusCode)
////
////	return nil
////}
//
//func StatusEncode(writer http.ResponseWriter, status int) error {
//
//	writer.WriteHeader(status)
//
//	return nil
//}
