package encoder

import (
	"github.com/aeralia/content_type/content_type"
	"github.com/gookit/goutil/arrutil"
)

type EncodersT[Type any] []EncoderT[Type]

func (receiver EncodersT[Type]) GetContentTypes() (result content_type.MediaTypes) {

	for _, encoder := range receiver {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

func (receiver EncodersT[Type]) Filter(filter func(v EncoderT[Type]) bool) EncodersT[Type] {

	return arrutil.Filter(receiver, filter)
}

func (receiver EncodersT[Type]) FilterContentType(request ContentTypesContainer) EncodersT[Type] {

	return receiver.Filter(func(v EncoderT[Type]) bool {

		for _, ctype := range v.ContentTypes() {

			if ctype.MatchesAny(request.ContentTypes()...) {
				return true
			}
		}

		return false
	})
}
