package encoder

import (
	"context"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/http_server/component"
	schema2 "github.com/aeralia/value/schema"
	"github.com/elnormous/contenttype"

	"net/http"
)

type Encoders[Type any] []Encoder[Type]

type Encoder[Type any] interface {
	content_types.ContentTypesGetter
	Encode(Parameter[Type]) error
}

type Schema /*[Type any] */ interface {
	//Encoder[Type]
	Schema() map[component.Component]schema2.Schema
}

type Base[Type any] interface {
	//contentType.ContentType
	//Encode(Writer http.ResponseWriter, response response.Header[reflection]) error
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
