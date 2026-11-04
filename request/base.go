package request

//
//import (
//	"net/http"
//	"slices"
//
//	"github.com/alumigo/function"
//	"github.com/alumigo/http_server/component"
//	"github.com/alumigo/http_server/decoder"
//)
//
//type StandardHandler[Data any] struct {
//	body           function.Factory[Data]
//	decoders       *decoder.Cached[Data]
//	hasBodyDecoder bool
//
//	ComposeRequestFromTyped[Data]
//}
//
//func NewBase[Data any](
//	body function.Factory[Data],
//	decoders decoder.Decoder[Data],
//) *StandardHandler[Data] {
//
//	result := &StandardHandler[Data]{}
//	result.ComposeRequestFromTyped = ComposeRequestFromTyped[Data]{
//		Handler: result,
//	}
//	result.SetBodyFactory(body)
//	result.SetDecoders(decoders)
//	return result
//}
//
//func (receiver *StandardHandler[Data]) SetDecoders(Decoders decoder.Decoder[Data]) {
//
//	receiver.decoders = decoder.NewCached(Decoders)
//	receiver.hasBodyDecoder = slices.Contains(Decoders.Components(), component.Body)
//
//}
//
//func (receiver *StandardHandler[Data]) Decoder() decoder.Decoder[Data] {
//
//	return receiver.decoders.Decoder()
//}
//
//func (receiver *StandardHandler[Data]) SetBodyFactory(body function.Factory[Data]) {
//
//	receiver.body = body
//}
//
//func (receiver *StandardHandler[Data]) Body() Data {
//
//	return receiver.body()
//}
//
//func (receiver *StandardHandler[Req]) Handle(req *http.Request) (result Req, err error) {
//
//	result = receiver.Body()
//	result, err = receiver.decoders.Decode(req, result)
//
//	return
//
//}
