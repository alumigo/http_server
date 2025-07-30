package http_server_decoder

import (
	"github.com/aeralia/http_server/http_server_source"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Header struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
	//http_server_source.Source
	//ComposeForSource[func(accessor.KeyValue) error]
}

func NewHeader() (result *Header) {

	result = &Header{
		//Source: http_server_source.Header,
	}
	//result.ComposeSourceStatic = NewComposeSourceStatic[func(accessor.KeyValue) error](http_server_source.Header, result)
	//result.ComposeForSource = NewComposeSourceFor[func(accessor.KeyValue) error](result)
	return result
}

func (receiver *Header) Source() http_server_source.Source {

	return http_server_source.Header
}

//func (receiver *Header) Source() []http_server_source.Source {
//
//	return []http_server_source.Source{
//		http_server_source.Header,
//	}
//}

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
