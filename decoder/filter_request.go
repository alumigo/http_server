package decoder

import (
	"net/http"

	"github.com/alumigo/content_type"
	"github.com/elnormous/contenttype"
)

func FilterRequest[Target any](decoder Decoder, req *http.Request) (Decoder, bool, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, false, mediaTypeError
	}

	result := Decoders{}
	for value := range decoder.Iterate {

		if content_type.MediaTypes(value.ContentTypes()).MatchContentType(mediaType) {
			result = append(result, value)
		}
	}

	return result, len(result) > 0, nil

	//return decoder.FilterT(func(target DecoderT[Target]) (bool, error) {
	//
	//	return content_type.MediaTypes(target.ContentTypes()).MatchContentType(mediaType), nil
	//})
	//result := lo.Filter(this, func(target DecoderT[Target], _ int) bool {
	//	return content_type.MediaTypes(target.ContentTypes()).MatchContentType(mediaType)
	//	//return UtilMatchMediaType(target, mediaType)
	//})

	//if len(result) == 0 {
	//	return nil, nil
	//}
	//
	//return result, nil
}
