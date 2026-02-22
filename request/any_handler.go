package request

//
//import (
//	"net/http"
//
//	"github.com/aeralia/http_server/decoder"
//	"github.com/samber/lo"
//)
//
//type AnyHandler[Req any] struct {
//	HandlerT[Req]
//}
//
//func NewAnyHandler[Req any](request HandlerT[Req]) *AnyHandler[Req] {
//	return &AnyHandler[Req]{
//		HandlerT: request,
//	}
//}
//
//func (receiver AnyHandler[Req]) BodyT() any {
//
//	return receiver.HandlerT.BodyT()
//}
//
//func (receiver AnyHandler[Req]) HandleT(req *http.Request) (any, error) {
//
//	return receiver.HandlerT.HandleT(req)
//}
//
//func (receiver AnyHandler[Req]) DecodersT() []decoder.DecoderT[any] {
//
//	return lo.Map(receiver.HandlerT.DecodersT(), func(item decoder.DecoderT[Req], index int) decoder.DecoderT[any] {
//		return decoder.NewAny(item)
//	})
//}
//
//func (receiver AnyHandler[Req]) Unwrap() any {
//
//	return receiver.HandlerT
//}
