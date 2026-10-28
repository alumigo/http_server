package encoder

import (
	"context"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"

	"net/http"
)

type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type Encoder[Type any] interface {
	EncoderAny
	ComposeEncoder[Type]
	//container.IterateValue[Encoder[Type]]
	Iterate(func(Encoder[Type]) bool)
}

type EncoderAny interface {
	ContentTypesContainer
	component.ContainerGet
	ComposeEncoderAny
	IterateAny(func(EncoderAny) bool)
}

type ComposeEncoder[Type any] interface {
	Encode(Parameter[Type]) error
}

type ComposeEncoderAny interface {
	EncodeAny(Parameter[any]) error
}

type Base[Type any] interface {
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
