package decoder

import (
	"net/http"

	"github.com/alumigo/errors"
	"github.com/alumigo/http_server/component"

	errors2 "github.com/alumigo/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type decoders = Decoders
type Decoders []DecoderAny

func NewDecodersFromT[Type any](decodersT []Decoder[Type]) Decoders {

	return ToDecoders(decodersT)
}

func (this Decoders) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item DecoderAny, _ int) []contenttype.MediaType {
		return item.ContentTypes()
	})
}

func (this Decoders) Components() []component.Component {

	results := make([]component.Component, 0, len(this))

	for _, item := range this {
		results = append(results, item.Components()...)
	}

	return results
}

func (this Decoders) DecodeAny(req *http.Request, target any) (any, error) {

	errs := map[any]error{}

	for _, parser := range this {

		var err error
		target, err = parser.DecodeAny(req, target)
		if err != nil {
			errs[parser.Components()] = err
		}
	}

	return target, errors2.NewInput(errors.NewMap(errs))

}

func (this Decoders) IterateAny(yield func(DecoderAny) bool) {

	for _, value := range this {

		for value2 := range value.IterateAny {

			if !yield(value2) {
				return
			}
		}
	}
}
