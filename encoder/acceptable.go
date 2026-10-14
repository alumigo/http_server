package encoder

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type EncodersAcceptableMediaTypeResultT[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoder    EncoderT[Type]
}

type Acceptable[Type any] struct {
	types []contenttype.MediaType

	header EncoderT[Type]
	body   map[string]*HeaderBody[Type]
}

func NewAcceptable[Type any](
	encoders EncoderT[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		body: make(map[string]*HeaderBody[Type]),
	}

	//var header EncoderT[Type]
	//{
	{
		header, ok := component.FilterIterator(encoders.IterateT, component.Header)
		if ok {
			result.header = EncodersT[Type](header)
		}
	}
	//}

	//

	body, ok := component.FilterIterator(encoders.IterateT, component.Body)
	if ok {

		bodies := map[string]EncodersT[Type]{}
		for _, encoder := range body {

			for _, mediaType := range encoder.ContentTypes() {

				mime := mediaType.MIME()
				//current := result.body[mediaType.MIME()]
				bodies[mime] = append(bodies[mime], encoder)
				result.types = append(result.types, mediaType)
			}
		}

		for mime, enc := range bodies {
			result.body[mime] = NewHeaderBody(result.header, EncoderT[Type](enc))
		}

	}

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

	result.Encoder, ok = receiver.body[result.MediaType.MIME()]
	if !ok {
		result.Encoder = receiver.header
	}

	return &result, nil

}
