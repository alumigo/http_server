package http_server_decoder

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/component"
	"net/http"
)

type Decoder[Target any] interface {
	Base[Target]
	Initialize(Target) error

	Source() http_server_component.Component
}

type WithParser interface {
	AddParser([]conversion.Convertible)
}

type Base[Target any] interface {
	content_types.ContentTypesGetter
	Decode(*http.Request, Target) (Target, error)
}
