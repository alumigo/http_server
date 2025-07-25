package decoder

import (
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
	"net/http"
)

//func (receiver Decoders[Source, Target]) IsBodyDecoder() bool {
//
//	for _, parser := range receiver {
//
//		if parser.IsBodyDecoder() {
//			return true
//		}
//	}
//
//	return false
//}

func ContentTypes[Source any, Target any](receiver Decoders[Target]) (results []contenttype.MediaType) {

	for _, parser := range receiver {

		results = append(results, parser.ContentTypes()...)
	}

	return
}

func Decodes[Target any](receiver Decoders[Target], req *http.Request, target Target) (Target, error) {

	for _, parser := range receiver {

		var err error
		target, err = parser.Decode(req, target)
		if err != nil {
			return target, err
		}
	}

	return target, nil
}

//func (receiver Decoders[Source, Target]) ToContentTypes() contentType.ContentTypesGetter[decoders[Source, Target]] {
//
//	return contentType.ContentTypesGetter[decoders[Source, Target]](receiver)
//}

func MatchRequestMediaType[Target any](receiver Decoders[Target], req *http.Request) ([]Decoder[Target], error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, mediaTypeError
	}

	result := arrutil.Filter(receiver, func(target Decoder[Target]) bool {

		contentTypes := target.ContentTypes()

		if len(contentTypes) == 0 {
			return true
		}

		for _, contentType := range contentTypes {

			if mediaType.Matches(contentType) {
				return true
			}
		}

		return false

	})

	if len(result) == 0 {
		return nil, nil
	}

	//return Decoders[Source /*, Target*/](result), nil
	return result, nil
}

func MatchRequestMediaTypeMediaType[Target any](receiver Decoders[Target], mediaType contenttype.MediaType) []Decoder[Target] {

	//mediaType, mediaTypeError := contenttype.GetMediaType(req)

	//if mediaTypeError != nil {
	//
	//	return nil, mediaTypeError
	//}

	result := arrutil.Filter(receiver, func(target Decoder[Target]) bool {

		contentTypes := target.ContentTypes()

		if len(contentTypes) == 0 {
			return true
		}

		for _, contentType := range contentTypes {

			if mediaType.Matches(contentType) {
				return true
			}
		}

		return false

	})

	if len(result) == 0 {
		return nil
	}

	//return Decoders[Source /*, Target*/](result), nil
	return result
}

func MatchRequestMediaTypeContentType(receiver []contenttype.MediaType, req *http.Request) (*contenttype.MediaType, error) {

	//req.WithContext()

	mediaType, mediaTypeError := contenttype.GetMediaType(req)
	//context.WithValue(req.Context())
	if mediaTypeError != nil {

		return nil, mediaTypeError
	}

	for _, ContentType := range receiver {

		if mediaType.Matches(ContentType) {
			return &ContentType, nil
		}
	}

	return nil, nil

}
