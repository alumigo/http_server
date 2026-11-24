package encoder

import (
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
}

type EncoderAny interface {
	ContentTypesContainer
	component.ContainerGet
	ComposeEncoderAny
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
	HttpRequest    *http.Request
	Response       Type
	StatusCode     int
	ResponseWriter http.ResponseWriter
	ContentType    contenttype.MediaType
}

func (from Parameter[Type]) WithData[ToType any](to ToType) Parameter[ToType] {

	return Parameter[ToType]{
		HttpRequest:    from.HttpRequest,
		Response:       to,
		StatusCode:     from.StatusCode,
		ResponseWriter: from.ResponseWriter,
		ContentType:    from.ContentType,
	}
}
