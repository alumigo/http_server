package http_server_decoder

import (
	"github.com/aeralia/http_server/http_server_source"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

var jsonContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("application/json"),
}

type Json struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
	//http_server_source.Source
	//ComposeForSource[func(accessor.KeyValue) error]
}

func NewJson() *Json {

	result := &Json{
		//Source: http_server_source.Body,
	}
	//result.ComposeForSource = NewComposeSourceFor[func(accessor.KeyValue) error](result)

	func(Decoder[func(accessor.KeyValue) error]) {}(result)

	return result
}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
}

func (receiver *Json) Source() http_server_source.Source {

	return http_server_source.Body

}

func (receiver *Json) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (func(accessor.KeyValue) error, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	src := accessor.NewGjson(gjson.ParseBytes(bytes))
	return data, data(src)
}
