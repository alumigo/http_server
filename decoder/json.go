package decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

var jsonContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("application/json"),
}

type Json struct {
	ComposeInitializeNoop[func(value.KeyValueGetter) error]
}

func NewJson() *Json {

	result := &Json{}

	func(Decoder[func(value.KeyValueGetter) error]) {}(result)

	return result
}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
}

func (receiver *Json) Source() component.Component {

	return component.Body

}

func (receiver *Json) Decode(
	req *http.Request,
	data func(value.KeyValueGetter) error,
) (func(value.KeyValueGetter) error, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	src := value.NewGjson(gjson.ParseBytes(bytes))
	return data, data(src)
}
