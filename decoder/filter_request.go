package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequest[Target any](decoders []Decoder[Target], req *http.Request) ([]Decoder[Target], bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	result := make([]Decoder[Target], 0, len(decoders))

	for _, value := range decoders {

		if content_type.MediaTypes(value.ContentTypes()).MatchContentType(mediaType) {
			result = append(result, value)
		}
	}

	return result, len(result) > 0, nil

}
