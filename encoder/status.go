package encoder

import (
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type Status struct {
	ComposeContentTypes
	ComposeFromTyped[struct{}]
	ComposeStatusHeader[struct{}]
}

func NewStatus(
	contentTypes []contenttype.MediaType,
) *Status {

	instance := &Status{
		ComposeContentTypes: contentTypes,
	}

	instance.ComposeFromTyped.Encoder = instance

	return instance
}

func NewStatusAll() *Status {

	return NewStatus([]contenttype.MediaType{content_type.All})
}

func (this *Status) Component() component.Component {

	return component.Header

}

func (this *Status) Encode(param Parameter[struct{}]) error {

	this.ComposeStatusHeader.Encode(param)
	return nil

}
