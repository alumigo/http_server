package decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Header struct {
	ComposeInitializeNoop[func(value.KeyValueGetter) error]
}

func NewHeader() (result *Header) {

	result = &Header{}
	return result
}

func (receiver *Header) Source() component.Component {

	return component.Header
}

func (receiver *Header) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Header) Decode(
	req *http.Request,
	data func(value.KeyValueGetter) error,
) (
	func(value.KeyValueGetter) error,
	error,
) {

	accessors := value.NewHeader(req.Header)
	return data, data(accessors)
}
