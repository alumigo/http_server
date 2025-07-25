package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	"github.com/aeralia/http_server/io"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"github.com/tidwall/gjson"
	io2 "io"
	"net/http"
)

type JsonInput struct {
}

func NewJsonInput() *JsonInput {

	result := &JsonInput{}

	return result
}

func (receiver *JsonInput) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		contenttype.NewMediaType("application/json"),
	}
}

func (receiver *JsonInput) Type() types.Type {

	return types.Body
}

func (receiver *JsonInput) Decode(req *http.Request, data io.Input[accessor.Value]) (io.Input[accessor.Value], error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	src := accessor.NewGjson(gjson.ParseBytes(bytes))

	err = data.Input(src)
	return data, err
}
