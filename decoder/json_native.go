package decoder

import (
	"encoding/json"
	io2 "io"
	"net/http"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

type JsonNative[Data any] struct {
	ComposeInitializeNoop
	ComposeDecoder[Data]
	ComposeContentTypes
}

func NewJsonNative[Data any]() *JsonNative[Data] {

	result := &JsonNative[Data]{}

	result.ComposeDecoder = ComposeDecoder[Data]{
		result,
	}

	result.ComposeContentTypes = []contenttype.MediaType{
		contenttype.NewMediaType("application/json"),
	}

	//func(DecoderT[func(value.GetKeyValue) error]) {}(result)

	return result
}

func (receiver *JsonNative[Data]) ContentTypes() []contenttype.MediaType {

	return content_types.Jsons

}

func (receiver *JsonNative[Data]) Source() component.Component {

	return component.Body

}

func (receiver *JsonNative[Data]) DecodeT(
	//rr Request,
	req *http.Request,
	data Data,
) (Data, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		var res Data
		return res, err
	}

	return data, json.Unmarshal(bytes, &data)
}
