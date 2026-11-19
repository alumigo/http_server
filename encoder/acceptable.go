package encoder

import (
	"net/http"

	"github.com/elnormous/contenttype"
)

type EncodersAcceptableMediaTypeResult[Type any] struct {
	MediaType  contenttype.MediaType
	Parameters contenttype.Parameters
	Encoders   []Encoder[Type]
}

type Acceptable[Type any] struct {
	types []contenttype.MediaType

	mapped  map[string][]Encoder[Type]
	encoder []Encoder[Type]
}

func NewAcceptable[Type any](
	encoders []Encoder[Type],
) *Acceptable[Type] {

	result := &Acceptable[Type]{
		mapped:  make(map[string][]Encoder[Type]),
		encoder: encoders,
	}

	for _, encoder := range encoders {

		for _, mediaType := range encoder.ContentTypes() {

			mime := mediaType.MIME()
			result.mapped[mime] = append(result.mapped[mime], encoder)
			result.types = append(result.types, mediaType)
		}

	}

	return result
}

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
