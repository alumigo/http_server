package encoder

import (
	"context"

	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"

	"net/http"
)

//	type ContentTypes interface {
//		container.MapGetT[int, contenttype.MediaType]
//		container.GetT[[]contenttype.MediaType]
//	}
type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type EncoderT[Type any] interface {
	//content_types.ContentTypesGetter
	ContentTypesContainer
	Component() component.Component
	ComposeEncoder
	ComposeEncoderT[Type]
}

type Encoder interface {
	//content_types.ContentTypesGetter
	ContentTypesContainer
	Component() component.Component
	ComposeEncoder
}

type ComposeEncoderT[Type any] interface {
	EncodeT(Parameter[Type]) error
}

type ComposeEncoder interface {
	Encode(Parameter[any]) error
}

//type Schema /*[Type any] */ interface {
//	Schema() map[component.Component]schema2.Schema
//}

type Base[Type any] interface {
	//contentType.ContentType
	//EncodeT(Writer http.ResponseWriter, response response.Header[reflection]) error
}

type Parameter[Type any] struct {
	Request     *http.Request
	Data        Type
	StatusCode  int
	Writer      http.ResponseWriter
	Context     context.Context
	ContentType contenttype.MediaType
}

func ParameterWithData[Type any, ToType any](from Parameter[Type], to ToType) Parameter[ToType] {

	return Parameter[ToType]{
		Data:        to,
		StatusCode:  from.StatusCode,
		Writer:      from.Writer,
		Context:     from.Context,
		ContentType: from.ContentType,
	}
}
