package decoder

import (
	"net/http"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type Noop[Type any] struct {
	ComposeDecoder[Type]
	ComposeIterateSelf[Type]
	ComposeIterateFromTyped[Type]
}

func NewNoop[Type any]() (result *Noop[Type]) {

	result = &Noop[Type]{}
	result.ComposeIterateSelf.DecoderT = result
	result.ComposeIterateFromTyped.DecoderT = result
	result.ComposeDecoder.DecoderT = result
	return result
}

func (receiver *Noop[Type]) Components() []component.Component {

	return nil
}

func (receiver *Noop[Type]) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Noop[Type]) DecodeT(
	req *http.Request,
	data Type,
) (
	Type,
	error,
) {

	return data, nil
}
