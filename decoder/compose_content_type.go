package decoder

import (
	"github.com/elnormous/contenttype"
)

type ComposeContentTypes []contenttype.MediaType

func (this ComposeContentTypes) ContentTypes() []contenttype.MediaType {

	return this
}
