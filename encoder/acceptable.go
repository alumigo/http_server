package encoder

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
	"github.com/gookit/goutil/arrutil"
)

type Acceptable[Type any] struct {
	//body  map[string]EncoderT[Type]
	types []contenttype.MediaType

	body2   map[string]int
	encodes []EncoderT[Type]
	nonBody []int
}

func NewAcceptable[Type any](
	encoders []EncoderT[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		encodes: encoders,
		//body:    make(map[string]EncoderT[Type]),
		body2: make(map[string]int),
	}

	for i, value := range encoders {
		if value.Component() != component.Body {
			result.nonBody = append(result.nonBody, i)
		}
	}

	//mapped := make(map[string]EncoderT[Type])
	//types := make([]contenttype.MediaType, 0, len(encoders))

	for i, encoder := range encoders {

		if encoder.Component() != component.Body {
			continue
		}

		for _, mediaType := range encoder.ContentTypes() {
			//result.body[mediaType.MIME()] = encoder
			result.types = append(result.types, mediaType)
			result.body2[mediaType.MIME()] = i
		}
	}

	return result
}

func (receiver Acceptable[Type]) Get(request *http.Request) (*EncodersAcceptableMediaTypeResultT[Type], error) {

	// TODO IMPROVE PERFORMANCE
	result := EncodersAcceptableMediaTypeResultT[Type]{
		Encoder: make([]EncoderT[Type], 0, len(receiver.encodes)),
	}

	var err error
	result.MediaType, result.Parameters, err = contenttype.GetAcceptableMediaType(request, receiver.types)
	if err != nil {
		if err == contenttype.ErrNoAcceptableTypeFound {
			return nil, nil
		}
		return nil, err
	}

	//var ok bool
	//result.Encoder, ok = receiver.body[result.MediaType.MIME()]
	//if ok {
	//	return &result, nil
	//}
	body, ok := receiver.body2[result.MediaType.MIME()]
	if !ok {
		return nil, nil
	}

	for i, value := range receiver.encodes {

		if i == body {
			result.Encoder = append(result.Encoder, value)
			continue
		}

		if arrutil.In(i, receiver.nonBody) {
			result.Encoder = append(result.Encoder, value)
			continue
		}
	}

	return &result, nil

}
