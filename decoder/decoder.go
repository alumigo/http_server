package decoder

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type decoder[Target any] = Decoder[Target]
type Decoder[Target any] interface {
	DecoderAny
	Decode(*http.Request, Target) (Target, error)
	//container.IterateValue[Decoder[Target]]
	Iterate(func(Decoder[Target]) bool)
}

type DecoderAny interface {
	Base
	DecodeAny(*http.Request, any) (any, error)
	IterateAny(func(DecoderAny) bool)
}

type Base interface {
	ContentTypesContainer
	component.ContainerGet
}

type Request interface {
	Body() any
	Method() string
	Path() string
}
