package decoder

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

//	type ContentTypes interface {
//		container.MapGetT[int, contenttype.MediaType]
//		container.GetT[[]contenttype.MediaType]
//	}
type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type DecoderT[Target any] interface {
	Decoder
	DecodeT( /*Request,*/ *http.Request, Target) (Target, error)
}

type Decoder interface {
	Base
	Decode( /*Request,*/ *http.Request, any) (any, error)
}

type Base interface {
	ContentTypesContainer
	//TODO Rename To Component
	Source() component.Component
	Initialize(Request) error
}

type Request interface {
	Body() any
	Method() string
	Path() string
}

//type Parameter[Type any] struct {
//	HttpRequest *http.Request
//	Request     Request
//	Data        Type
//}
