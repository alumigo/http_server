package request

//
//import (
//	"net/http"
//
//	"github.com/alumigo/http_server/decoder"
//)
//
//type ComposeRequestFromTyped[Req any] struct {
//	Handler Handler[Req]
//}
//
//func (this *ComposeRequestFromTyped[Req]) BodyAny() any {
//
//	return this.Handler.Body()
//}
//
//func (this *ComposeRequestFromTyped[Req]) DecoderAny() decoder.DecoderAny {
//
//	return this.Handler.Decoder()
//}
//
//func (this *ComposeRequestFromTyped[Req]) HandleAny(req *http.Request) (any, error) {
//
//	return this.Handler.Handle(req)
//}
