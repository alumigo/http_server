package errors

import (
	"github.com/aeralia/content_type/content_types"
	contenttype2 "github.com/elnormous/contenttype"
	"github.com/samber/lo"

	"net/http"
)

type MediaTypeNotFound struct {
	Requested []string
	Accepted  []contenttype2.MediaType
}

func NewMediaTypeNotFoundFromRequestDecoders[Type content_types.ContentTypesGetter](req *http.Request, encoders []Type) *MediaTypeNotFound {

	return &MediaTypeNotFound{
		Requested: req.Header.Values("Accept"),
		Accepted: lo.FlatMap(encoders, func(item Type, index int) []contenttype2.MediaType {
			return item.ContentTypes()
		}),
	}
}

func (receiver *MediaTypeNotFound) Error() string {

	return "media type not found"
}
