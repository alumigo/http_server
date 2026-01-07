package decoder

import (
	"net/http"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/component"
)

type Decoder[Target any] interface {
	Base[Target]
	//Initialize(Target) error

	Source() component.Component
}

type WithParser interface {
	AddParser([]conversion.Convertible)
}

type Base[Target any] interface {
	content_types.ContentTypesGetter
	Decode(*http.Request, Target) (Target, error)
}
