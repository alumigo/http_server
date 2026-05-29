package decoder

import (
	io2 "io"
	"net/http"

	"github.com/aeralia/content_type/content_type"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/errors"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
)

type JsonSonic struct {
	ComposeInitializeNoop
	ComposeDecoder[func(container.MapGetValue) error]
	ComposeContentTypes
}

func NewJsonSonic() *JsonSonic {

	result := &JsonSonic{}

	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}
	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.Json,
	}

	return result
}

//func (receiver *JsonSonic) ContentTypes() []contenttype.MediaType {
//
//	return content_type.Jsons
//}

func (receiver *JsonSonic) Source() component.Component {

	return component.Body

}

func (receiver *JsonSonic) DecodeT(
	req *http.Request,
	data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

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
