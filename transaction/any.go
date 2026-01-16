package transaction

//
//import (
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//)
//
//type Any[Req any, Res any] struct {
//	TransactionT[Req, Res]
//}
//
//func NewToAny[Req any, Res any](subject TransactionT[Req, Res]) *Any[Req, Res] {
//	return &Any[Req, Res]{
//		TransactionT: subject,
//	}
//}
//
//func (receiver *Any[Req, Res]) RequestT() request.RequestT[any] {
//
//	return request.NewAny(receiver.TransactionT.RequestT())
//}
//
//func (receiver *Any[Req, Res]) ResponseT() response.ResponseT[any] {
//
//	return response.NewAny[Res](receiver.TransactionT.ResponseT())
//}
//
//func (receiver *Any[Req, Res]) Unwrap() any {
//
//	return response.NewAny[Res](receiver.TransactionT.ResponseT())
//}
