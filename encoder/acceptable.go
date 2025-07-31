package http_server_encoder

import (
	"github.com/elnormous/contenttype"
	"net/http"
)

type Acceptable[Type any] struct {
	encoders map[string]Encoder[Type]
	types    []contenttype.MediaType
}

func NewAcceptable[Type any](
	encoders []Encoder[Type],
) *Acceptable[Type] {

	mapped := make(map[string]Encoder[Type])
	types := make([]contenttype.MediaType, 0, len(encoders))

	for _, encoder := range encoders {

		for _, mediaType := range encoder.ContentTypes() {
			mapped[mediaType.MIME()] = encoder
			types = append(types, mediaType)
		}
	}

	return &Acceptable[Type]{
		encoders: mapped,
		types:    types,
	}
}

func (receiver Acceptable[Type]) Get(request *http.Request) (*EncodersAcceptableMediaTypeResult[Type], error) {

	result := EncodersAcceptableMediaTypeResult[Type]{}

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

	if ok {
		return &result, nil
	}

	return nil, nil

}
