package decoder

import (
	io2 "io"
	"net/http"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/errors"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
)

var jsonContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("application/json"),
}

type JsonSonic struct {
	ComposeInitializeNoop
	ComposeDecoder[func(container.MapGetValue) error]
}

func NewJsonSonic() *JsonSonic {

	result := &JsonSonic{}

	//func(DecoderT[func(container.MapGetValue) error]) {}(result)

	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}

	return result
}

//func (receiver *JsonSonic) Initialize(Request) bool {
//
//	return true
//}

func (receiver *JsonSonic) ContentTypes() []contenttype.MediaType {

	return content_types.Jsons
}

func (receiver *JsonSonic) Source() component.Component {

	return component.Body

}

func (receiver *JsonSonic) DecodeT(
	//rr Request,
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
