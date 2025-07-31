package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

var jsonContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("application/json"),
}

type Json struct {
	ComposeInitializeNoop[func(value.KeyValue) error]
}

func NewJson() *Json {

	result := &Json{}

	func(Decoder[func(value.KeyValue) error]) {}(result)

	return result
}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
}

func (receiver *Json) Source() http_server_component.Component {

	return http_server_component.Body

}

func (receiver *Json) Decode(
	req *http.Request,
	data func(value.KeyValue) error,
) (func(value.KeyValue) error, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	src := value.NewGjson(gjson.ParseBytes(bytes))
	return data, data(src)
}
