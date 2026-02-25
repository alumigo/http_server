package transaction

//
//import (
//	"net/http"
//
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//)
//
//type ErrorAny[Req any, TransformerSchema any, Err error] struct {
//	ErrorT[Req, TransformerSchema, Err]
//}
//
//func NewErrorAny[Req any, TransformerSchema any, Err error](exchange ErrorT[Req, TransformerSchema, Err]) *ErrorAny[Req, TransformerSchema, Err] {
//	return &ErrorAny[Req, TransformerSchema, Err]{
//		ErrorT: exchange,
//	}
//}
//
//func (receiver *ErrorAny[Req, TransformerSchema, Err]) Unwrap() any {
//
//	return receiver.ErrorT
//}
//
////func (receiver *ErrorAny[Req, TransformerSchema]) DecodersT() []decoder.DecoderT[error] {
////
////	return decoders.ToErrors(receiver.ErrorExchange.DecodersT())
////}
//
//func (receiver *ErrorAny[Req, TransformerSchema, Err]) Response() response.ResponseT[any] {
//
//	return response.NewAny(receiver.ErrorT.Response())
//}
//
//func (receiver *ErrorAny[Req, TransformerSchema, Err]) Request() request.HandlerT[any] {
//
//	return request.NewAnyHandler(receiver.ErrorT.Request())
//}
//
//func (receiver *ErrorAny[Req, TransformerSchema, Err]) Handle(req *http.Request, res http.ResponseWriter, e error) error {
//
//	if assertedReq, ok := e.(Err); ok {
//		return receiver.ErrorT.Handle(req, res, assertedReq)
//	}
//
//	return e
//
//}
