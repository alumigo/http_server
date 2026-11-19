package encoder

import (
	"net/http"

	"github.com/elnormous/contenttype"
)

type EncodersAcceptableMediaTypeResult[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	//Header     Encoder[Type]
	Encoders []Encoder[Type]
}

type Acceptable[Type any] struct {
	types []contenttype.MediaType

	//headerMap map[string]Encoders[Type]
	mapped  map[string][]Encoder[Type]
	encoder []Encoder[Type]
}

func NewAcceptable[Type any](
	encoders []Encoder[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		mapped: make(map[string][]Encoder[Type]),
		//bodyMap:   make(map[string]Encoders[Type]),
		encoder: encoders,
	}

	//sources := map[component.Component]map[string]Encoders[Type]{
	//	component.Header: result.headerMap,
	//	component.Body:   result.bodyMap,
	//}
	for _, encoder := range encoders {

		//for comp, maps := range sources {
		//	componentEncoders := component.FilterIterator(enc.Iterate, comp)

		//for _, componentEncoder := range componentEncoders {

		for _, mediaType := range encoder.ContentTypes() {

			mime := mediaType.MIME()
			result.mapped[mime] = append(result.mapped[mime], encoder)
			result.types = append(result.types, mediaType)
		}
		//}

		//}
	}

	return result
}

//func (this *Acceptable[Type]) Encoder() []Encoder[Type] {
//
//	return this.encoder
//}
//
//func (this *Acceptable[Type]) EncoderAny() []EncoderAny {
//
//	return this.encoder
//}

func (this *Acceptable[Type]) Get(request *http.Request) (EncodersAcceptableMediaTypeResult[Type], error) {

	result := EncodersAcceptableMediaTypeResult[Type]{}
	var err error

	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, this.types)
	if err != nil {

		if err != contenttype.ErrNoAcceptableTypeFound {
			return result, err
		}
		return result, nil
	}

	result.Encoders, _ = this.mapped[result.MediaType.MIME()]
	return result, nil

}

//
//type EncodersAcceptableMediaTypeResult[Type any] struct {
//	MediaType  contenttype.MediaType
//	Parameters contenttype.Parameters
//	Header     Encoder[Type]
//	Body       Encoder[Type]
//}
//
//type Acceptable[Type any] struct {
//	types []contenttype.MediaType
//
//	headerMap map[string]Encoders[Type]
//	bodyMap   map[string]Encoders[Type]
//	encoder   Encoder[Type]
//}
//
//func NewAcceptable[Type any](
//	encoder Encoder[Type],
//) *Acceptable[Type] {
//
//	result := &Acceptable[Type]{
//		headerMap: make(map[string]Encoders[Type]),
//		bodyMap:   make(map[string]Encoders[Type]),
//		encoder:   encoder,
//	}
//
//	sources := map[component.Component]map[string]Encoders[Type]{
//		component.Header: result.headerMap,
//		component.Body:   result.bodyMap,
//	}
//	for enc := range encoder.Iterate {
//
//		for comp, maps := range sources {
//			componentEncoders := component.FilterIterator(enc.Iterate, comp)
//
//			for _, componentEncoder := range componentEncoders {
//
//				for _, mediaType := range componentEncoder.ContentTypes() {
//
//					mime := mediaType.MIME()
//					maps[mime] = append(maps[mime], componentEncoder)
//					result.types = append(result.types, mediaType)
//				}
//			}
//
//		}
//	}
//
//	return result
//}
//
//func (this *Acceptable[Type]) Encoder() Encoder[Type] {
//
//	return this.encoder
//}
//
//func (this *Acceptable[Type]) EncoderAny() EncoderAny {
//
//	return this.encoder
//}
//
//func (this *Acceptable[Type]) Get(request *http.Request) (EncodersAcceptableMediaTypeResult[Type], error) {
//
//	result := EncodersAcceptableMediaTypeResult[Type]{}
//	var err error
//
//	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, this.types)
//	if err != nil {
//		if err != contenttype.ErrNoAcceptableTypeFound {
//			return result, err
//		}
//		return result, nil
//	}
//
//	result.Header, _ = this.headerMap[result.MediaType.MIME()]
//
//	body, _ := this.bodyMap[result.MediaType.MIME()]
//	if len(body) > 0 {
//		result.Body = body[0]
//	}
//
//	return result, nil
//
//}
