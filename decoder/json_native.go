package decoder

import (
	"encoding/json"
	io2 "io"
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type JsonNative[Data any] struct {
	//ComposeInitializeNoop
	ComposeDecoder[Data]
	ComposeIterateSelf[Data]
	ComposeIterateFromTyped[Data]
	ComposeContentTypes
	//ComposeFilterRequest[Data]
}

func NewJsonNative[Data any]() *JsonNative[Data] {

	result := &JsonNative[Data]{}

	result.ComposeDecoder.DecoderT = result
	result.ComposeIterateSelf.DecoderT = result
	result.ComposeIterateFromTyped.DecoderT = result
	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.Json,
	}

	return result
}

func (receiver *JsonNative[Data]) Components() []component.Component {

	return []component.Component{
		component.Body,
	}
}

func (receiver *JsonNative[Data]) DecodeT(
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
