package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequest[Target any](decoder Decoder[Target], req *http.Request) (Decoder[Target], bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	result := Decoders[Target]{}
	for value := range decoder.Iterate {

		if content_type.MediaTypes(value.ContentTypes()).MatchContentType(mediaType) {
			result = append(result, value)
		}
	}

	return result, len(result) > 0, nil

}
