package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequestAny(decoder []DecoderAny, req *http.Request) ([]DecoderAny, bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	result := make([]DecoderAny, 0, len(decoder))

	for _, value := range decoder {

		if content_type.MediaTypes(value.ContentTypes()).MatchContentType(mediaType) {
			result = append(result, value)
		}
	}

	return result, len(result) > 0, nil

}
