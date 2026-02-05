package encoder

import (
	"github.com/aeralia/content_type/content_types"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
)

type EncodersAcceptableMediaTypeResultT[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    []EncoderT[Type]
}
type EncodersAcceptableMediaTypeResult struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    []Encoder
}

//func (receiver EncodersT[reflection]) ToAny() []EncoderT[any] {
//
//	return arrutil.Map(receiver, func(input EncoderT[reflection]) (EncoderT[any], bool) {
//		return NewAny[reflection](input), true
//	})
//}

func (receiver EncodersT[Type]) GetContentTypes() (result content_types.MediaTypes) {

	for _, encoder := range receiver {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

// func (receiver EncodersT[reflection]) GetAcceptableMediaType(request *http.RequestT) (*EncodersAcceptableMediaTypeResultT[reflection], error) {
//
//		for _, enc := range receiver {
//
//			result := EncodersAcceptableMediaTypeResultT[reflection]{
//				EncoderT: enc,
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

//func GetAcceptableMediaType[Type any](receiver EncodersT[Type], request *http.Request) (*EncodersAcceptableMediaTypeResultT[Type], error) {
//
//	mapped := make(map[string]EncoderT[Type])
//	types := make([]contenttype.MediaType, 0, len(receiver))
//
//	for _, encoder := range receiver {
//
//		for _, mediaType := range encoder.ContentTypes() {
//			mapped[mediaType.MIME()] = encoder
//			types = append(types, mediaType)
//		}
//	}
//
//	result := EncodersAcceptableMediaTypeResultT[Type]{}
//
//	var err error
//	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, types)
//	if err != nil {
//		if err == contenttype.ErrNoAcceptableTypeFound {
//			return nil, nil
//		}
//		return nil, err
//	}
//
//	var ok bool
//	result.Encoder, ok = mapped[result.MediaType.MIME()]
//
//	if ok {
//		return &result, nil
//	}
//
//	return nil, nil
//
//}

//func (receiver EncodersT[reflection]) EncodeT(response Parameter[reflection]) error {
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
//		//return encoder.EncodeT(res)
//	}
//
//	return nil
//}

func (receiver EncodersT[Type]) Filter(filter func(v EncoderT[Type]) bool) EncodersT[Type] {

	return arrutil.Filter(receiver, filter)
}

func (receiver EncodersT[Type]) FilterContentType(request content_types.ContentTypesGetter) EncodersT[Type] {

	return receiver.Filter(func(v EncoderT[Type]) bool {

		for _, ctype := range v.ContentTypes() {

			if ctype.MatchesAny(request.ContentTypes()...) {
				return true
			}
		}

		return false
	})
}
