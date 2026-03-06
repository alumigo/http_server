package encoder

import (
	"github.com/elnormous/contenttype"
)

type ComposeContentTypes []contenttype.MediaType

//func NewComposeContentType(values ...contenttype.MediaType) ComposeContentType {
//	return ComposeContentType{
//		contentTypes: values,
//	}
//}

func (this ComposeContentTypes) ContentTypes() []contenttype.MediaType {

	return this
}
