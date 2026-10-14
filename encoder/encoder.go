package encoder

import (
	"context"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"

	"net/http"
)

type ContentTypesContainer interface {
	ContentTypes() []contenttype.MediaType
}

type EncoderT[Type any] interface {
	//ContentTypesContainer
	//Component() component.Component
	Encoder
	ComposeEncoderT[Type]
	container.IterateValueT[EncoderT[Type]]
	//IterateT(func(EncoderT[Type]) bool)
	//FlattenT() []EncoderT[Type]

	//FilterT(
	//	func(EncoderT[Type]) (bool, error),
	//) (EncoderT[Type], bool, error)
}

type Encoder interface {
	//container.IterateValue[Encoder]
	ContentTypesContainer
	component.ContainerGet
	//Component() []component.Component
	ComposeEncoder
	//container.IterateValueT[Encoder]
	Iterate(func(Encoder) bool)
	//Flatten() []Encoder
	//Filter(
	//	func(Encoder) (bool, error),
	//) (Encoder, bool, error)
}

type ComposeEncoderT[Type any] interface {
	EncodeT(Parameter[Type]) error
}

type ComposeEncoder interface {
	Encode(Parameter[any]) error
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
