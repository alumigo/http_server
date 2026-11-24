package encoder

import (
	"unsafe"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type String struct {
	ComposeContentTypes
	ComposeFromTyped[string]
	ComposeContentTypeHeader[string]
	ComposeStatusHeader[string]

	bytes *Bytes
}

func NewString(
	contentTypes []contenttype.MediaType,
) *String {

	instance := &String{
		bytes: NewBytes(contentTypes),
	}

	instance.ComposeFromTyped.Encoder = instance

	instance.ComposeContentTypes = instance.bytes.ComposeContentTypes

	return instance
}

func (receiver *String) Component() component.Component {

	return component.Body

}

func (receiver *String) Encode(
	parameter Parameter[string],
) error {

	bytes := unsafe.Slice(unsafe.StringData(parameter.Response), len(parameter.Response))

	return receiver.bytes.Encode(parameter.WithData(bytes))

}
