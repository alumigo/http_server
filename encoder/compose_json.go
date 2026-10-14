package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
	"github.com/goccy/go-json"
)

type JsonOpt[Body any] func(o *ComposeJson[Body])

func JsonOptContentType(parameter contenttype.Parameters) JsonOpt[any] {

	return func(j *ComposeJson[any]) {
		j.SetContentTypeParameter(parameter)
	}
}

func JsonOptEncoding(encoding []json.EncodeOptionFunc) JsonOpt[any] {

	return func(j *ComposeJson[any]) {
		j.EncodeOption = encoding
	}
}

type ComposeJson[Body any] struct {
	EncodeOption []json.EncodeOptionFunc
	header       *Header

	ComposeContentTypes
	//ComposeFromTyped[Body]
	//ComposeFilter[Body]
}

func NewComposeJson[Body any](
	options ...JsonOpt[Body],
) *ComposeJson[Body] {

	instance := &ComposeJson[Body]{
		header: NewHeader(),
	}

	//instance.ComposeFilter.EncoderT = instance

	//instance.ComposeFromTyped.EncoderT = instance

	instance.SetContentTypeParameter(nil)

	for _, option := range options {
		option(instance)
	}

	return instance
}

func (receiver *ComposeJson[Body]) SetContentTypeParameter(
	parameter contenttype.Parameters,
) {

	receiver.ComposeContentTypes = []contenttype.MediaType{
		{
			Type:       "application",
			Subtype:    "json",
			Parameters: parameter,
		},
	}
}

func (receiver *ComposeJson[Body]) Components() []component.Component {

	return []component.Component{component.Body}

}
