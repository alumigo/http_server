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

func (receiver *Header) Initialize(target accessor.TSet[accessor.KeyValue]) {

}

func (receiver *Header) Decode(req *http.Request, data accessor.TSet[accessor.KeyValue]) (accessor.TSet[accessor.KeyValue], error) {

	accessors := accessor.NewHeader(req.Header)
	err := data.Set(accessors)
	return data, err
}
