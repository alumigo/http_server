package transaction

//
//import (
//	"github.com/aeralia/http_server/request"
//	"github.com/aeralia/http_server/response"
//)
//
//type Any[Req any, TransformerSchema any] struct {
//	TransactionT[Req, TransformerSchema]
//}
//
//func NewToAny[Req any, TransformerSchema any](subject TransactionT[Req, TransformerSchema]) *Any[Req, TransformerSchema] {
//	return &Any[Req, TransformerSchema]{
//		TransactionT: subject,
//	}
//}
//
//func (receiver *Any[Req, TransformerSchema]) RequestT() request.RequestT[any] {
//
//	return request.NewAny(receiver.TransactionT.RequestT())
//}
//
//func (receiver *Any[Req, TransformerSchema]) ResponseT() response.ResponseT[any] {
//
//	return response.NewAny[TransformerSchema](receiver.TransactionT.ResponseT())
//}
//
//func (receiver *Any[Req, TransformerSchema]) Unwrap() any {
//
//	return response.NewAny[TransformerSchema](receiver.TransactionT.ResponseT())
//}
