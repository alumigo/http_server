package request

//
//import (
//	"net/http"
//
//	"github.com/aeralia/http_server/decoder"
//	"github.com/samber/lo"
//)
//
//type Any[Req any] struct {
//	RequestT[Req]
//}
//
//func NewAny[Req any](request RequestT[Req]) *Any[Req] {
//	return &Any[Req]{
//		RequestT: request,
//	}
//}
//
//func (receiver Any[Req]) BodyT() any {
//
//	return receiver.RequestT.BodyT()
//}
//
//func (receiver Any[Req]) HandleT(req *http.Request) (any, error) {
//
//	return receiver.RequestT.HandleT(req)
//}
//
//func (receiver Any[Req]) DecodersT() []decoder.DecoderT[any] {
//
//	return lo.Map(receiver.RequestT.DecodersT(), func(item decoder.DecoderT[Req], index int) decoder.DecoderT[any] {
//		return decoder.NewAny(item)
//	})
//}
//
//func (receiver Any[Req]) Unwrap() any {
//
//	return receiver.RequestT
//}
