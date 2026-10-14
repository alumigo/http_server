package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequest(decoder Decoder, req *http.Request) (Decoder, bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	return decoder.Filter(func(target Decoder) (bool, error) {
		return content_type.MediaTypes(target.ContentTypes()).MatchContentType(mediaType), nil
	})

}
