package encoder

import (
	"io"

	"github.com/elnormous/contenttype"
)

type ReaderClose[RC io.ReadCloser] struct {
	*Reader[RC]
	ErrorLogger func(error)
}

func NewReaderClose[R io.ReadCloser](
	contentTypes []contenttype.MediaType,
	errorLogger func(error),
) *ReaderClose[R] {

	result := &ReaderClose[R]{
		Reader:      NewReader[R](contentTypes),
		ErrorLogger: errorLogger,
	}

	result.ComposeFromTyped.Encoder = result
	result.ComposeContentTypes = contentTypes

	return result
}

func (this *ReaderClose[RC]) Encode(param Parameter[RC]) error {

	defer func() {
		dErr := param.Response.Close()
		if dErr != nil {
			this.ErrorLogger(dErr)
		}
	}()

	return this.Reader.Encode(param)

}
