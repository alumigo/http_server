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
	types []contenttype.MediaType

	encoders map[string][]EncoderT[Type]
}

func NewAcceptable[Type any](
	encoders []EncoderT[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		encoders: make(map[string][]EncoderT[Type]),
	}

	var headers []EncoderT[Type]

	for _, value := range encoders {

		switch value.Component() {

		case component.Header:
			headers = append(headers, value)
		}

	}

	for _, encoder := range encoders {

		if encoder.Component() != component.Body {

			continue
		}

		for _, mediaType := range encoder.ContentTypes() {

			var encodes []EncoderT[Type]
			encodes = append(encodes, headers...)
			encodes = append(encodes, encoder)

			result.encoders[mediaType.MIME()] = slices.Clip(encodes)
			result.types = append(result.types, mediaType)
		}
	}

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

	result.Encoder, ok = receiver.encoders[result.MediaType.MIME()]
	if !ok {
		return nil, nil
	}

	return &result, nil

}
