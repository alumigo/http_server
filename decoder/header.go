package decoder

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
)

type Header struct {
	ComposeInitializeNoop[func(container.MapGetValue) error]

	ComposeDecoder[func(container.MapGetValue) error]
}

func NewHeader() (result *Header) {

	result = &Header{}
	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}
	return result
}

func (receiver *Header) Source() component.Component {

	return component.Header
}

func (receiver *Header) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Header) DecodeT(
	req *http.Request,
	data func(container.MapGetValue) error,
) (
	func(container.MapGetValue) error,
	error,
) {

	accessors := container.NewHeader(req.Header)
	return data, data(accessors)
}
