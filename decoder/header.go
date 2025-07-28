package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Header struct {
}

func NewHeader() (result *Header) {

	result = &Header{}

	return result
}

func (receiver *Header) Type() types.Type {

	return types.Header
}

func (receiver *Header) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Header) Initialize(target func(accessor.KeyValue) error) {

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
