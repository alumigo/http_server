package http_server_encoder

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
	"net/http"
)

type EncodersAcceptableMediaTypeResult[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    Encoder[Type]
}

//func (receiver Encoders[reflection]) ToAny() []Encoder[any] {
//
//	return arrutil.Map(receiver, func(input Encoder[reflection]) (Encoder[any], bool) {
//		return NewAny[reflection](input), true
//	})
//}

func (receiver Encoders[Type]) GetContentTypes() (result content_types.MediaTypes) {

	for _, encoder := range receiver {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

// func (receiver Encoders[reflection]) GetAcceptableMediaType(request *http.Request) (*EncodersAcceptableMediaTypeResult[reflection], error) {
//
//		for _, enc := range receiver {
//
//			result := EncodersAcceptableMediaTypeResult[reflection]{
//				Encoder: enc,
//			}
//
//			var err error
//			types := enc.ContentTypesGetter()
//			result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, types)
//			if err != nil {
//				if err == contenttype.ErrNoAcceptableTypeFound {
//					continue
//				}
//				return nil, err
//			}
//
//			return &result, nil
//		}
//
//		return nil, nil
//	}

func GetAcceptableMediaType[Type any](receiver Encoders[Type], request *http.Request) (*EncodersAcceptableMediaTypeResult[Type], error) {

	mapped := make(map[string]Encoder[Type])
	types := make([]contenttype.MediaType, 0, len(receiver))

	for _, encoder := range receiver {

		for _, mediaType := range encoder.ContentTypes() {
			mapped[mediaType.MIME()] = encoder
			types = append(types, mediaType)
		}
	}

	result := EncodersAcceptableMediaTypeResult[Type]{}

	var err error
	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, types)
	if err != nil {
		if err == contenttype.ErrNoAcceptableTypeFound {
			return nil, nil
		}
		return nil, err
	}

	var ok bool
	result.Encoder, ok = mapped[result.MediaType.MIME()]

	if ok {
		return &result, nil
	}

	return nil, nil

}

//func (receiver Encoders[reflection]) Encode(response Parameter[reflection]) error {
//
//	for _, encoder := range receiver {
//
//		mime, ok := contentType.MediaTypes(encoder.ContentTypesGetter()).MatchResponse(response.Mimes)
//		if !ok {
//			continue
//		}
//
//		res := response
//		res.Mimes = []contenttype.MediaType{mime}
//
//		//return encoder.Encode(res)
//	}
//
//	return nil
//}

func (receiver Encoders[Type]) Filter(filter func(v Encoder[Type]) bool) Encoders[Type] {

	return arrutil.Filter(receiver, filter)
}

func (receiver Encoders[Type]) FilterContentType(request content_types.ContentTypesGetter) Encoders[Type] {

	return receiver.Filter(func(v Encoder[Type]) bool {

		for _, ctype := range v.ContentTypes() {

			if ctype.MatchesAny(request.ContentTypes()...) {
				return true
			}
		}

		return false
	})
}
