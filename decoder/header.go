package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	data2 "github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type Header struct {
	//ComposeInitializeNoop
	ComposeDecoder[func(container.MapGetValue) error]
	ComposeIterateSelf[func(container.MapGetValue) error]
	ComposeIterateFromTyped[func(container.MapGetValue) error]
}

func NewHeader() (result *Header) {

	result = &Header{}
	result.ComposeDecoder.DecoderT = result
	result.ComposeIterateSelf.DecoderT = result
	result.ComposeIterateFromTyped.DecoderT = result
	return result
}

func (receiver *Header) Components() []component.Component {

	return []component.Component{
		component.Header,
	}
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

	accessors := data2.NewHeader(req.Header)
	return data, data(accessors)
}
