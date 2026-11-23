package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
	"github.com/goccy/go-json"
)

type JsonOption[Body any] func(o *ComposeJson[Body])

func JsonOptionContentType(parameter contenttype.Parameters) JsonOption[any] {

	return func(j *ComposeJson[any]) {
		j.SetContentTypeParameter(parameter)
	}
}

func JsonOptionEncoding(encoding []json.EncodeOptionFunc) JsonOption[any] {

	return func(j *ComposeJson[any]) {
		j.EncodeOption = encoding
	}
}

type ComposeJson[Body any] struct {
	ComposeContentTypes
	ComposeContentTypeHeader[Body]

	EncodeOption []json.EncodeOptionFunc
	header       *Header
}

func NewComposeJson[Body any](
	options ...JsonOption[Body],
) *ComposeJson[Body] {

	instance := &ComposeJson[Body]{
		header: NewHeader(),
	}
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

func (receiver *ComposeJson[Body]) Component() component.Component {

	return component.Body

}
