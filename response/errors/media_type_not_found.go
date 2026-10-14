package errors

import (
	"net/http"

	"github.com/alumigo/http_server/encoder"
	contenttype2 "github.com/elnormous/contenttype"
)

type MediaTypeNotFound struct {
	Requested []string
	Accepted  []contenttype2.MediaType
}

func NewMediaTypeNotFoundFromRequestDecoders[Type encoder.ContentTypesContainer](req *http.Request, encoders Type) *MediaTypeNotFound {

	return &MediaTypeNotFound{
		Requested: req.Header.Values("Accept"),
		Accepted:  encoders.ContentTypes(),
	}
}

func (receiver *MediaTypeNotFound) Error() string {

	return "media type not found"
}
