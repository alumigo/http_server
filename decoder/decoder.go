package decoder

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/decoder/types"
	"net/http"
)

type Decoders[Target any] []Decoder[Target]

type Decoder[Target any] interface {
	Base
	Initialize(Target)
	Decode(*http.Request, Target) (Target, error)
}

type WithParser interface {
	AddParser([]conversion.Convertible)
}

type Base interface {
	content_types.ContentTypesGetter
	Type() types.Type
}
