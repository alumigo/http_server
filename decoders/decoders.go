package decoders

import (
	"net/http"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/errors/errors"
	"github.com/aeralia/http_server/decoder"
	errors2 "github.com/aeralia/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type decoders[Target any] = Decoders[Target]
type Decoders[Target any] []decoder.DecoderT[Target]

func (this Decoders[Target]) Initialize(t Target) error {

	//var errs []error
	//
	//for _, val := range this {
	//
	//	errs = append(errs, val.Initialize(t))
	//}
	//
	//return errorss.NewErrors(errs)
	return nil
}

func (this Decoders[Target]) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item decoder.DecoderT[Target], _ int) []contenttype.MediaType {
		return item.ContentTypes()
	})
}

//func (this DecodersT[Target]) Source() []http_server_source.Source {
//
//	return lo.FlatMap(this, func(item DecoderT[Target], _ int) []http_server_source.Source {
//		return item.Source()
//	})
//}

//func (this DecodersT[Target]) ForSource(source http_server_source.Source) (DecoderT[Target], bool) {
//
//	results := lo.TypeFilter(this, func(item DecoderT[Target], _ int) bool {
//		return item.SupportSource(source)
//
//	})
//
//	return results, len(results) > 0
//}

func (this Decoders[Target]) Decode( /*rr decoder.Request, */ req *http.Request, target Target) (Target, error) {

	errs := map[any]error{}
	for _, parser := range this {

		var err error
		target, err = parser.DecodeT( /*rr,*/ req, target)
		if err != nil {
			errs[parser.Source()] = err
		}
	}

	return target, errors2.NewInput(errors.NewMap(errs))
}

func (this Decoders[Target]) FilterRequest(req *http.Request) ([]decoder.DecoderT[Target], error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, mediaTypeError
	}

	result := lo.Filter(this, func(target decoder.DecoderT[Target], _ int) bool {
		return content_types.MediaTypes(target.ContentTypes()).MatchContentType(mediaType)
		//return UtilMatchMediaType(target, mediaType)
	})

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}

//func (this DecodersT[Target]) SupportSource(t http_server_source.Source) bool {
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

//func (receiver DecodersT[Source, Target]) IsBodyDecoder() bool {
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

func Decodes[Target any](receiver Decoders[Target] /*rr decoder.Request,*/, req *http.Request, target Target) (Target, error) {

	errs := map[any]error{}
	for _, parser := range receiver {

		var err error
		target, err = parser.DecodeT( /*rr,*/ req, target)
		if err != nil {
			errs[parser.Source()] = err
		}
	}

	return target, errors.NewMap(errs)
}

//func (receiver DecodersT[Source, Target]) ToContentTypes() contentType.ContentTypesGetter[decoders[Source, Target]] {
//
//	return contentType.ContentTypesGetter[decoders[Source, Target]](receiver)
//}

func MatchRequestMediaTypeMediaType[Target any](receiver Decoders[Target], mediaType contenttype.MediaType) []decoder.DecoderT[Target] {

	//mediaType, mediaTypeError := contenttype.GetMediaType(req)

	//if mediaTypeError != nil {
	//
	//	return nil, mediaTypeError
	//}

	result := arrutil.Filter(receiver, func(target decoder.DecoderT[Target]) bool {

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

	//return DecodersT[Source /*, Target*/](result), nil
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
