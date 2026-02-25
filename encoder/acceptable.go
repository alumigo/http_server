package encoder

import (
	"net/http"
	"slices"

	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

type EncodersAcceptableMediaTypeResultT[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    []EncoderT[Type]
}

type Acceptable[Type any] struct {
	//body  map[string]EncoderT[Type]
	types []contenttype.MediaType

	encoders map[string][]EncoderT[Type]

	//bodies  []EncoderT[Type]
	//status  []EncoderT[Type]
	//headers []EncoderT[Type]
}

func NewAcceptable[Type any](
	encoders []EncoderT[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		//encodes: encoders,
		//body:    make(map[string]EncoderT[Type]),
		encoders: make(map[string][]EncoderT[Type]),
	}

	var status []EncoderT[Type]
	var headers []EncoderT[Type]

	for _, value := range encoders {

		switch value.Component() {

		case component.Header:
			headers = append(headers, value)

			//case component.Status:
			//	status = append(status, value)
		}

	}

	for _, encoder := range encoders {

		if encoder.Component() != component.Body {

			continue
		}

		for _, mediaType := range encoder.ContentTypes() {

			var encodes []EncoderT[Type]
			encodes = append(encodes, status...)
			encodes = append(encodes, headers...)
			encodes = append(encodes, encoder)

			result.encoders[mediaType.MIME()] = slices.Clip(encodes)
			result.types = append(result.types, mediaType)
		}
	}

	//mapped := make(map[string]EncoderT[Type])
	//types := make([]contenttype.MediaType, 0, len(encoders))

	//for i, encoder := range encoders {
	//
	//	if encoder.Component() != component.Body {
	//		continue
	//	}
	//
	//	for _, mediaType := range encoder.ContentTypes() {
	//		//result.body[mediaType.MIME()] = encoder
	//		result.types = append(result.types, mediaType)
	//		result.body2[mediaType.MIME()] = i
	//	}
	//}

	return result
}

func (receiver Acceptable[Type]) Get(request *http.Request) (*EncodersAcceptableMediaTypeResultT[Type], error) {

	result := EncodersAcceptableMediaTypeResultT[Type]{}

	var err error
	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, receiver.types)
	if err != nil {
		if err == contenttype.ErrNoAcceptableTypeFound {
			return nil, nil
		}
		return nil, err
	}

	var ok bool
	//result.TransformerEncoder, ok = receiver.body[result.MediaType.MIME()]
	//if ok {
	//	return &result, nil
	//}
	result.Encoder, ok = receiver.encoders[result.MediaType.MIME()]
	if !ok {
		return nil, nil
	}

	//for i, value := range receiver.body {
	//
	//	if i == body {
	//		result.TransformerEncoder = append(result.TransformerEncoder, value)
	//		continue
	//	}
	//
	//	if arrutil.In(i, receiver.nonBody) {
	//		result.TransformerEncoder = append(result.TransformerEncoder, value)
	//		continue
	//	}
	//}

	return &result, nil

}
