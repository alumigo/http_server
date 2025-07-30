package http_server_decoder

import (
	"github.com/aeralia/http_server/http_server_source"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

type JsonV2 struct {
}

func NewJsonV2() *JsonV2 {

	result := &JsonV2{}

	return result
}

func (receiver *JsonV2) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		contenttype.NewMediaType("application/json"),
	}
}

func (receiver *JsonV2) Source() http_server_source.Source {

	return http_server_source.Body
}

func (receiver *JsonV2) Decode(req *http.Request, data accessor.Settable) (accessor.Settable, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	src := accessor.NewGjson(gjson.ParseBytes(bytes))

	err = data.SetValue(src)
	return data, err
}
