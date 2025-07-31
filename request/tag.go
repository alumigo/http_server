package http_server_request

//
//import (
//	"gogon/http_server/body"
//	"gogon/http_server/decoder"
//	"net/http"
//)
//
//type tag[Data any] struct {
//	request *Std[Data]
//}
//
//func NewTag[Data any](
//	method string,
//	path string,
//	body body.Body[Data],
//	decoders []decoder.decoders[*http.Request /*, Data*/],
//	//mappers map[types.reflection]string,
//	decoder decoder.decoders[Data],
//) *tag[Data] {
//
//	return &tag[Data]{
//		request: NewStdParam(method, path, body, decoders),
//	}
//}
//
//func (receiver *tag[Data]) decoders() []decoder.decoders[*http.Request /*, Data*/] {
//
//	return receiver.Decoders
//}
//
//func (receiver *tag[Data]) Body() body.Body[Data] {
//
//	return receiver.Bodies
//}
//
//func (receiver *tag[Body]) Method() string {
//
//	return receiver.Methods
//}
//
//func (receiver *tag[Body]) Path() string {
//
//	return receiver.Paths
//}
