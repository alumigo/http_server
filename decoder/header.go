package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Header struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
}

func NewHeader() (result *Header) {

	result = &Header{}
	return result
}

func (receiver *Header) Source() http_server_component.Component {

	return http_server_component.Header
}

func (receiver *Header) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Header) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (
	func(accessor.KeyValue) error,
	error,
) {

	accessors := accessor.NewHeader(req.Header)
	return data, data(accessors)
}
