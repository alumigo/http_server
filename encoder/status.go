package http_server_encoder

import (
	"github.com/aeralia/content_type/content_types"
	"net/http"
)

type Status[Type any] struct {
	ContentType content_types.ContentTypesGetter
}

func NewStatus[Type any](contentType content_types.ContentTypesGetter) *Status[Type] {
	return &Status[Type]{
		ContentType: contentType,
	}
}

func (receiver *Status[Type]) Encode(writer http.ResponseWriter, response Parameter[Type]) error {

	writer.WriteHeader(response.StatusCode)

	return nil
}

func StatusEncode(writer http.ResponseWriter, status int) error {

	writer.WriteHeader(status)

	return nil
}
