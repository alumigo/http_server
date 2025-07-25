package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	"github.com/aeralia/http_server/io"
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

func (receiver *Header) Decode(req *http.Request, data io.Input[accessor.Value]) (io.Input[accessor.Value], error) {

	accessors := accessor.NewHeader(req.Header)
	err := data.Input(accessors)
	return data, err
}
