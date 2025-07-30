package http_server_decoder

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/conversion/conversion"
	"github.com/aeralia/http_server/http_server_source"
	"net/http"
)

type Decoder[Target any] interface {
	Base[Target]
	Initialize(Target) error

	Source() http_server_source.Source

	//ForSource(t http_server_source.Source) (Decoder[Target], bool)
	//SupportSource(t http_server_source.Source) bool
}

type WithParser interface {
	AddParser([]conversion.Convertible)
}

type Base[Target any] interface {
	content_types.ContentTypesGetter
	Decode(*http.Request, Target) (Target, error)
	//Source() http_server_source.Source
}

//type ForSource[Target any] interface {
//	ForSource(source http_server_source.Source) Decoder[Target]
//}
