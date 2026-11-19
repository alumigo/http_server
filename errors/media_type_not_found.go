package errors

//import (
//	"net/http"
//
//	"github.com/alumigo/http_server/encoder"
//	contenttype2 "github.com/elnormous/contenttype"
//)
//
//type EncoderMediaTypeNotFoundFromRequest struct {
//	Requested []string
//	Accepted  []contenttype2.MediaType
//}
//
//func NewEncoderMediaTypeNotFoundFromRequest[Type encoder.ContentTypesContainer](req *http.Request, encoders Type) *EncoderMediaTypeNotFoundFromRequest {
//
//	return &EncoderMediaTypeNotFoundFromRequest{
//		Requested: req.Header.Values("Accept"),
//		Accepted:  encoders.ContentTypes(),
//	}
//}
//
//func (receiver *EncoderMediaTypeNotFoundFromRequest) Error() string {
//
//	return "media type not found"
//}
