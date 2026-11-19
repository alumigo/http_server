package encoder

import (
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type NoContent struct {
	ComposeFromTyped[struct{}]
}

func NewNoContent() *NoContent {

	instance := &NoContent{}

	instance.ComposeFromTyped.Encoder = instance

	return instance
}

func (this *NoContent) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{content_type.All}
}

func (receiver *NoContent) Components() component.Component {

	return component.Body

}

func (receiver *NoContent) Encode(
	Parameter[struct{}],
) error {

	return nil

}
