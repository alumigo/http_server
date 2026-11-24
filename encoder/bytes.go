package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type Bytes struct {
	ComposeContentTypes
	ComposeFromTyped[[]byte]
	ComposeContentTypeHeader[[]byte]
	ComposeStatusHeader[[]byte]
}

func NewBytes(
	contentTypes []contenttype.MediaType,
) *Bytes {

	instance := &Bytes{}

	instance.ComposeFromTyped.Encoder = instance
	instance.ComposeContentTypes = contentTypes

	return instance
}

func (this *Bytes) Component() component.Component {

	return component.Body

}

func (this *Bytes) Encode(
	parameter Parameter[[]byte],
) (err error) {

	this.ComposeContentTypeHeader.Encode(parameter)

	this.ComposeStatusHeader.Encode(parameter)

	_, err = parameter.ResponseWriter.Write(parameter.Response)
	return err

}
