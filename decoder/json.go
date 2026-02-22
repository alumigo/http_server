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
	ComposeInitializeNoop
	ComposeDecoder[func(container.MapGetValue) error]
}

func NewJson() *Json {

	result := &Json{}

	//func(DecoderT[func(container.MapGetValue) error]) {}(result)

	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}

	return result
}

//func (receiver *Json) Initialize(Request) bool {
//
//	return true
//}

func (receiver *Json) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
}

func (receiver *Json) Source() component.Component {

	return component.Body

}

func (receiver *Json) DecodeT(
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
