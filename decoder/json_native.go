package decoder

import (
	"encoding/json"
	io2 "io"
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

type JsonNative[Data any] struct {
	ComposeInitializeNoop
	ComposeDecoder[Data]
}

func NewJsonNative[Data any]() *JsonNative[Data] {

	result := &JsonNative[Data]{}

	result.ComposeDecoder = ComposeDecoder[Data]{
		result,
	}

	//func(DecoderT[func(value.GetKeyValue) error]) {}(result)

	return result
}

func (receiver *JsonNative[Data]) ContentTypes() []contenttype.MediaType {

	return jsonContentTypes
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
