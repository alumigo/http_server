package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

type Json struct {
}

func NewJson() *Json {

	result := &Json{}

	return result
}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		contenttype.NewMediaType("application/json"),
	}
}

func (receiver *Json) Initialize(target func(accessor.KeyValue) error) {

}

func (receiver *Json) Type() types.Type {

	return types.Body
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

	//result := parsed.NewResult(req, src, receiver.reflection())

	return data, data(src)
}
