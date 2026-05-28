package decoder

import (
	"net/http"

	"github.com/aeralia/content_type/content_type"
	"github.com/aeralia/errors/errors"
	errors2 "github.com/aeralia/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
	"github.com/samber/lo"
)

type decoders[Target any] = Decoders[Target]
type Decoders[Target any] []DecoderT[Target]

func (this Decoders[Target]) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item DecoderT[Target], _ int) []contenttype.MediaType {
		return item.ContentTypes()
	})
}

func (this Decoders[Target]) Decode(req *http.Request, target Target) (Target, error) {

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

func (this Decoders[Target]) FilterRequest(req *http.Request) ([]DecoderT[Target], error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)

	if mediaTypeError != nil {

		return nil, mediaTypeError
	}

	result := lo.Filter(this, func(target DecoderT[Target], _ int) bool {
		return content_type.MediaTypes(target.ContentTypes()).MatchContentType(mediaType)
		//return UtilMatchMediaType(target, mediaType)
	})

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}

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

func MatchRequestMediaTypeMediaType[Target any](receiver Decoders[Target], mediaType contenttype.MediaType) []DecoderT[Target] {

	result := arrutil.Filter(receiver, func(target DecoderT[Target]) bool {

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

	return result
}

func MatchRequestMediaTypeContentType(receiver []contenttype.MediaType, req *http.Request) (*contenttype.MediaType, error) {

	mediaType, mediaTypeError := contenttype.GetMediaType(req)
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
