package response

//
//import (
//	"net/http"
//
//	"github.com/alumigo/errors"
//	"github.com/alumigo/http_server/encoder"
//)
//
//type ComposeFromTyped[Req any] struct {
//	ComposeResponse[Req]
//}
//
//func (this *ComposeFromTyped[Req]) BodyAny() any {
//
//	return this.Body()
//}
//
//func (this *ComposeFromTyped[Req]) EncoderAny() encoder.EncoderAny {
//
//	return this.Encoder()
//}
//
//func (this *ComposeFromTyped[Req]) HandleAny(req *http.Request, rw http.ResponseWriter, res any) error {
//
//	asserted, ok := res.(Req)
//	if !ok {
//		return errors.NewTypeFromValue(res, asserted)
//	}
//
//	return this.Handle(req, rw, asserted)
//
//}
