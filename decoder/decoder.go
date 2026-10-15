package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type decoderT[Target any] = DecoderT[Target]
type DecoderT[Target any] interface {
	Decoder
	DecodeT(*http.Request, Target) (Target, error)
	container.IterateValueT[DecoderT[Target]]
}

type Decoder interface {
	Base
	Decode(*http.Request, any) (any, error)
	Iterate(func(Decoder) bool)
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
