package decoder

import (
	"net/http"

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
	//MatchRequestT(*http.Request) (DecoderT[Target], error)
	FilterT(func(DecoderT[Target]) (bool, error)) (DecoderT[Target], bool, error)
}

type Decoder interface {
	Base
	Decode(*http.Request, any) (any, error)
	//MatchRequest(*http.Request) (Decoder, error)
	Filter(func(Decoder) (bool, error)) (Decoder, bool, error)
}

type Base interface {
	ContentTypesContainer
	//TODO Rename To Component
	Source() []component.Component
	//Initialize(Request) error
}

type Request interface {
	Body() any
	Method() string
	Path() string
}
