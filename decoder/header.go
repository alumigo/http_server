package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	data2 "github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type Header struct {
	ComposeDecoder[func(container.GetAny) error]
}

func NewHeader() (result *Header) {

	result = &Header{}
	result.ComposeDecoder.Decoder = result
	return result
}

func (receiver *Header) Component() component.Component {

	return component.Header

}

func (receiver *Header) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Header) Decode(
	req *http.Request,
	data func(container.GetAny) error,
) (
	func(container.GetAny) error,
	error,
) {

	accessors := data2.NewHeader(req.Header)
	return data, data(accessors)
}
