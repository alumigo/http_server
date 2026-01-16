package transaction

//
//import (
//	"net/http"
//
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//)
//
//type ErrorAny[Req any, Res any, Err error] struct {
//	ErrorT[Req, Res, Err]
//}
//
//func NewErrorAny[Req any, Res any, Err error](exchange ErrorT[Req, Res, Err]) *ErrorAny[Req, Res, Err] {
//	return &ErrorAny[Req, Res, Err]{
//		ErrorT: exchange,
//	}
//}
//
//func (receiver *ErrorAny[Req, Res, Err]) Unwrap() any {
//
//	return receiver.ErrorT
//}
//
////func (receiver *ErrorAny[Req, Res]) DecodersT() []decoder.DecoderT[error] {
////
////	return decoders.ToErrors(receiver.ErrorExchange.DecodersT())
////}
//
//func (receiver *ErrorAny[Req, Res, Err]) Response() response.ResponseT[any] {
//
//	return response.NewAny(receiver.ErrorT.Response())
//}
//
//func (receiver *ErrorAny[Req, Res, Err]) Request() request.HandlerT[any] {
//
//	return request.NewAnyHandler(receiver.ErrorT.Request())
//}
//
//func (receiver *ErrorAny[Req, Res, Err]) Handle(req *http.Request, res http.ResponseWriter, e error) error {
//
//	if assertedReq, ok := e.(Err); ok {
//		return receiver.ErrorT.Handle(req, res, assertedReq)
//	}
//
//	return e
//
//}
