package encoder

import (
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type NoContent struct {
	ComposeFromTyped[struct{}]
	ComposeIterateSelf[struct{}]
	ComposeIterateFromTyped[struct{}]
}

func NewNoContent() *NoContent {

	instance := &NoContent{}

	instance.ComposeFromTyped.Encoder = instance
	instance.ComposeIterateSelf.Encoder = instance
	instance.ComposeIterateFromTyped.Encoder = instance

	return instance
}

func (this *NoContent) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{content_type.All}
}

func (receiver *NoContent) Components() []component.Component {

	return []component.Component{component.Body}

}

func (receiver *NoContent) Encode(
	Parameter[struct{}],
) error {

	return nil

}
