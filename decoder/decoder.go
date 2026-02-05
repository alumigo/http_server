package decoder

import (
	"net/http"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/http_server/component"
)

type DecoderT[Target any] interface {
	Decoder
	DecodeT(*http.Request, Target) (Target, error)
}

type Decoder interface {
	Base
	Decode(*http.Request, any) (any, error)
}

type Base interface {
	content_types.ContentTypesGetter
	//TODO Rename To Component
	Source() component.Component
}
