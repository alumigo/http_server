package request

//
//import (
//	"github.com/alumigo/function"
//	"github.com/alumigo/http_server/decoder"
//)
//
//type StandardConfig[Data any] struct {
//	*StandardHandler[Data]
//	method string
//	path   string
//
//	//WrapRequest[Data]
//}
//
//type Standard[Data any] struct {
//	*StandardHandler[Data]
//	method string
//	path   string
//
//	ComposeRequestFromTyped[Data]
//}
//
//func NewStandard[Data any](
//	method string,
//	path string,
//	body function.Factory[Data],
//	decoders decoder.Decoder[Data],
//) *Standard[Data] {
//
//	result := &Standard[Data]{
//		StandardHandler: NewBase(body, decoders),
//	}
//
//	result.ComposeRequestFromTyped = ComposeRequestFromTyped[Data]{
//		Handler: result,
//	}
//	result.SetPath(path)
//	result.SetMethod(method)
//	return result
//}
//
//func (receiver *Standard[Body]) SetMethod(method string) {
//
//	receiver.method = method
//}
//
//func (receiver *Standard[Body]) Method() string {
//
//	return receiver.method
//}
//
//func (receiver *Standard[Body]) SetPath(path string) {
//
//	receiver.path = path
//}
//
//func (receiver *Standard[Body]) Path() string {
//
//	return receiver.path
//}
