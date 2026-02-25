package response

//
//import (
//	"net/http"
//
//	"github.com/aeralia/http_server/encoder"
//	"github.com/samber/lo"
//)
//
//type Any[Req any] struct {
//	ResponseT[Req]
//}
//
//func NewAny[Req any](res ResponseT[Req]) *Any[Req] {
//	return &Any[Req]{
//		ResponseT: res,
//	}
//}
//
//func (receiver Any[Req]) Body() any {
//
//	return receiver.ResponseT.BodyT()
//}
//
//func (receiver Any[Req]) HandleT(req *http.Request) (*encoder.EncodersAcceptableMediaTypeResultT[any], any, error) {
//
//	enc, b, err := receiver.ResponseT.HandleT(req)
//	if err != nil {
//		return nil, b, err
//	}
//
//	result := &encoder.EncodersAcceptableMediaTypeResultT[any]{
//		MediaType:  enc.MediaType,
//		Parameters: enc.Parameters,
//		TransformerEncoder:    encoder.NewAny(enc.TransformerEncoder),
//	}
//
//	return result, b, err
//}
//
//func (receiver Any[Req]) EncodersT() []encoder.EncoderT[any] {
//
//	return lo.Map(receiver.ResponseT.EncodersT(), func(item encoder.EncoderT[Req], index int) encoder.EncoderT[any] {
//		return encoder.NewAny(item)
//	})
//}
//
//func (receiver Any[Req]) Unwrap() any {
//
//	return receiver.ResponseT
//}
//
////func (receiver Any[Req]) Unwrap(a errorx.Unwrapper) optionFn {
////
////	return receiver.RequestT
////}
