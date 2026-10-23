package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequestAny[Target any](decoder DecoderAny, req *http.Request) (DecoderAny, bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	result := DecodersAny{}
	for value := range decoder.IterateAny {

		if content_type.MediaTypes(value.ContentTypes()).MatchContentType(mediaType) {
			result = append(result, value)
		}
	}

	return result, len(result) > 0, nil

}
