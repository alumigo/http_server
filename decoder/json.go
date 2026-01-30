package decoder

import (
	io2 "io"
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/errors"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
)

var jsonContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("application/json"),
}

type Json struct {
	ComposeInitializeNoop[func(container.KeyValueGetter) error]
	ComposeDecoder[func(container.KeyValueGetter) error]
}

func NewJson() *Json {

	result := &Json{}

	//func(DecoderT[func(container.KeyValueGetter) error]) {}(result)

	result.ComposeDecoder = ComposeDecoder[func(container.KeyValueGetter) error]{
		result,
	}

	return result
}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
}

func (receiver *Json) Source() component.Component {

	return component.Body

}

func (receiver *Json) DecodeT(
	req *http.Request,
	data func(container.KeyValueGetter) error,
) (func(container.KeyValueGetter) error, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, errors.NewInput(err)
	}

	src, err := container.NewJson(bytes)
	if err != nil {
		return nil, errors.NewInput(err)
	}
	return data, data(src)
}
