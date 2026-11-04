package request

//
//import (
//	"net/http"
//
//	"github.com/alumigo/http_server/decoder"
//)
//
//type Request[Req any] interface {
//	RequestAny
//	Handler[Req]
//	EndPoint
//}
//type RequestAny interface {
//	HandlerAny
//	EndPoint
//}
//
//type Handler[Req any] interface {
//	HandlerAny
//	Body() Req
//	Decoder() decoder.Decoder[Req]
//	Handle(*http.Request) (Req, error)
//}
//
//type HandlerAny interface {
//	BodyAny() any
//	DecoderAny() decoder.DecoderAny
//	HandleAny(*http.Request) (any, error)
//}
//
//type EndPoint interface {
//	Method() string
//	Path() string
//}
