package request

//
//import (
//	"gogon/http_server/body"
//	"gogon/http_server/decoder"
//	"net/http"
//)
//
//type tag[Data any] struct {
//	request *StdRequest[Data]
//}
//
//func NewTag[Data any](
//	method string,
//	path string,
//	body body.BodyT[Data],
//	decoders []decoder.decoders[*http.RequestT /*, Data*/],
//	//mappers map[types.reflection]string,
//	decoder decoder.decoders[Data],
//) *tag[Data] {
//
//	return &tag[Data]{
//		request: NewRequest(method, path, body, decoders),
//	}
//}
//
//func (receiver *tag[Data]) decoders() []decoder.decoders[*http.RequestT /*, Data*/] {
//
//	return receiver.DecodersT
//}
//
//func (receiver *tag[Data]) BodyT() body.BodyT[Data] {
//
//	return receiver.Bodies
//}
//
//func (receiver *tag[BodyT]) Method() string {
//
//	return receiver.Methods
//}
//
//func (receiver *tag[BodyT]) Path() string {
//
//	return receiver.Paths
//}
