package decoder

import (
	"net/http"

	"github.com/alumigo/errors"
	"github.com/alumigo/http_server/component"

	errors2 "github.com/alumigo/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type decodersT[Target any] = DecodersT[Target]
type DecodersT[Target any] []DecoderT[Target]

func (this DecodersT[Target]) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item DecoderT[Target], _ int) []contenttype.MediaType {
		return item.ContentTypes()
	})
}

func (this DecodersT[Target]) Components() []component.Component {

	results := make([]component.Component, 0, len(this))

	for _, item := range this {
		results = append(results, item.Components()...)
	}

	return results
}

func (this DecodersT[Target]) Decode(r *http.Request, a any) (any, error) {

	return DecodeFromTyped[Target](this, r, a)

}

func (this DecodersT[Target]) DecodeT(req *http.Request, target Target) (Target, error) {

	errs := map[any]error{}
	for _, parser := range this {

		var err error
		target, err = parser.DecodeT( /*rr,*/ req, target)
		if err != nil {
			for _, source := range parser.Components() {
				errs[source] = err
			}
		}
	}

	return target, errors2.NewInput(errors.NewMap(errs))
}

//func (this DecodersT[Target]) FilterRequest(req *http.Request) ([]DecoderT[Target], error) {
//
//	mediaType, mediaTypeError := contenttype.GetMediaType(req)
//
//	if mediaTypeError != nil {
//
//		return nil, mediaTypeError
//	}
//
//	result := lo.Filter(this, func(target DecoderT[Target], _ int) bool {
//		return content_type.MediaTypes(target.ContentTypes()).MatchContentType(mediaType)
//		//return UtilMatchMediaType(target, mediaType)
//	})
//
//	if len(result) == 0 {
//		return nil, nil
//	}
//
//	return result, nil
//}
//
//func (this DecodersT[Target]) FilterT(fn func(DecoderT[Target]) (bool, error)) (DecoderT[Target], bool, error) {
//
//	results := make(DecodersT[Target], 0, len(this))
//
//	for _, value := range this {
//
//		result, ok, err := value.FilterT(fn)
//		if err != nil {
//			return nil, false, err
//		}
//		if ok {
//			results = append(results, result)
//		}
//	}
//
//	return results, len(results) > 0, nil
//}
//
//func (this DecodersT[Target]) Filter(fn func(Decoder) (bool, error)) (Decoder, bool, error) {
//
//	results := make(Decoders, 0, len(this))
//
//	for _, value := range this {
//
//		result, ok, err := value.Filter(fn)
//		if err != nil {
//			return nil, false, err
//		}
//		if ok {
//			results = append(results, result)
//		}
//	}
//
//	return results, len(results) > 0, nil
//}

func (this DecodersT[Target]) Iterate(yield func(Decoder) bool) {

	this.IterateT(func(e DecoderT[Target]) bool {
		return yield(e)
	})
}

func (this DecodersT[Target]) IterateT(yield func(DecoderT[Target]) bool) {

	for _, value := range this {

		for value2 := range value.IterateT {

			if !yield(value2) {
				return
			}
		}
	}
}

//func ContentTypes[Source any, Target any](receiver DecodersT[Target]) (results []contenttype.MediaType) {
//
//	for _, parser := range receiver {
//
//		results = append(results, parser.ContentTypes()...)
//	}
//
//	return
//}
//
//func Decodes[Target any](receiver DecodersT[Target] /*rr decoder.Request,*/, req *http.Request, target Target) (Target, error) {
//
//	errs := map[any]error{}
//	for _, parser := range receiver {
//
//		var err error
//		target, err = parser.DecodeT( /*rr,*/ req, target)
//		if err != nil {
//			errs[parser.Source()] = err
//		}
//	}
//
//	return target, errors.NewMap(errs)
//}
//
//func MatchRequestMediaTypeMediaType[Target any](receiver DecodersT[Target], mediaType contenttype.MediaType) []DecoderT[Target] {
//
//	result := arrutil.Filter(receiver, func(target DecoderT[Target]) bool {
//
//		contentTypes := target.ContentTypes()
//
//		if len(contentTypes) == 0 {
//			return true
//		}
//
//		for _, contentType := range contentTypes {
//
//			if mediaType.Matches(contentType) {
//				return true
//			}
//		}
//
//		return false
//
//	})
//
//	if len(result) == 0 {
//		return nil
//	}
//
//	return result
//}
//
//func MatchRequestMediaTypeContentType(receiver []contenttype.MediaType, req *http.Request) (*contenttype.MediaType, error) {
//
//	mediaType, mediaTypeError := contenttype.GetMediaType(req)
//	if mediaTypeError != nil {
//
//		return nil, mediaTypeError
//	}
//
//	for _, ContentType := range receiver {
//
//		if mediaType.Matches(ContentType) {
//			return &ContentType, nil
//		}
//	}
//
//	return nil, nil
//
//}
