package encoder

import (
	"github.com/aeralia/http_server/component"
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
	WrapEncoder[Body]
}

func NewComposeJson[Body any](
	options ...JsonOpt[Body],
) *ComposeJson[Body] {

	instance := &ComposeJson[Body]{
		header: NewHeader(),
	}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	//instance.ComposeContentType = NewComposeContentType()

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

//func (receiver *ComposeJson[Body]) ContentTypes() []contenttype.MediaType {
//
//	return receiver.contentType.GetT()
//}

func (receiver *ComposeJson[Body]) Component() component.Component {

	return component.Body

}
