package encoder

import (
	"io"

	"github.com/elnormous/contenttype"
)

type Reader[R io.Reader] struct {
	ComposeContentTypeHeader[R]
	ComposeStatusHeader[R]
	ComposeFromTyped[R]
	ComposeContentTypes
}

func NewReader[R io.Reader](
	contentTypes []contenttype.MediaType,
) *Reader[R] {

	result := &Reader[R]{}

	result.ComposeFromTyped.Encoder = result
	result.ComposeContentTypes = contentTypes

	return result
}

func (this *Reader[R]) Encode(param Parameter[R]) (err error) {

	this.ComposeContentTypeHeader.Encode(param)
	this.ComposeStatusHeader.Encode(param)

	_, err = io.Copy(param.ResponseWriter, param.Response)
	return err
}
