package http_server_decoders

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/errors/errors/errors"
	"github.com/aeralia/http_server/decoder"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
	"net/http"
)

type decoders[Target any] = Decoders[Target]
type Decoders[Target any] []http_server_decoder.Decoder[Target]

func (this Decoders[Target]) Initialize(t Target) error {

	var errs []error

	for _, val := range this {

		errs = append(errs, val.Initialize(t))
	}

	return errors.NewErrors(errs)
}

func (this Decoders[Target]) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item http_server_decoder.Decoder[Target], _ int) []contenttype.MediaType {
		return item.ContentTypes()
	})
}

//func (this Decoders[Target]) Source() []http_server_source.Source {
//
//	return lo.FlatMap(this, func(item Decoder[Target], _ int) []http_server_source.Source {
//		return item.Source()
//	})
//}

//func (this Decoders[Target]) ForSource(source http_server_source.Source) (Decoder[Target], bool) {
//
//	results := lo.Filter(this, func(item Decoder[Target], _ int) bool {
//		return item.SupportSource(source)
//
//	})
//
//	return results, len(results) > 0
//}

func (this Decoders[Target]) Decode(req *http.Request, target Target) (Target, error) {

	for _, parser := range this {

		var err error
		target, err = parser.Decode(req, target)
		if err != nil {
			return target, err
		}
	}

	return target, nil
}

func (this Decoders[Target]) FilterRequest(req *http.Request) ([]http_server_decoder.Decoder[Target], error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, mediaTypeError
	}

	result := lo.Filter(this, func(target http_server_decoder.Decoder[Target], _ int) bool {
		return content_types.MediaTypes(target.ContentTypes()).MatchContentType(mediaType)
		//return UtilMatchMediaType(target, mediaType)
	})

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}

//func (this Decoders[Target]) SupportSource(t http_server_source.Source) bool {
//
//	for _, parser := range this {
//
//		if parser.SupportSource(t) {
//			return true
//		}
//	}
//
//	return false
//}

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

func MatchRequestMediaTypeMediaType[Target any](receiver Decoders[Target], mediaType contenttype.MediaType) []http_server_decoder.Decoder[Target] {

	//mediaType, mediaTypeError := contenttype.GetMediaType(req)

	//if mediaTypeError != nil {
	//
	//	return nil, mediaTypeError
	//}

	result := arrutil.Filter(receiver, func(target http_server_decoder.Decoder[Target]) bool {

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
