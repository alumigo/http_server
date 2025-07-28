package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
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

func (receiver *JsonInput) Initialize(target func(accessor.KeyValue) error) {

}

//func (receiver *JsonInput) Decode(req *http.Request, data func(accessor.KeyValue) error) (func(accessor.KeyValue) error, error) {
//
//	bytes, err := io2.ReadAll(req.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	src := accessor.NewGjson(gjson.ParseBytes(bytes))
//
//	err = data.Set(src)
//	return data, err
//}
