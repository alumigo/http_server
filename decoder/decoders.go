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
type Decoders []Decoder

func NewDecodersFromT[Type any](decodersT []DecoderT[Type]) Decoders {

	return ToDecoders(decodersT)
}

func (this Decoders) ContentTypes() []contenttype.MediaType {

	return lo.FlatMap(this, func(item Decoder, _ int) []contenttype.MediaType {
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

func (this Decoders) Decode(req *http.Request, target any) (any, error) {

	errs := map[any]error{}

	for _, parser := range this {

		var err error
		target, err = parser.Decode(req, target)
		if err != nil {
			errs[parser.Components()] = err
		}
	}

	return target, errors2.NewInput(errors.NewMap(errs))

}

//
//func (this Decoders) Filter(fn func(Decoder) (bool, error)) (Decoder, bool, error) {
//
//	results := make(Decoders, 0, len(this))
//
//	for _, value := range this {
//
//		result, ok, err := value.Filter(fn)
//		if err != nil {
//			return nil, false, err
//		}
//		if ok {
//			results = append(results, result)
//		}
//	}
//
//	return results, len(results) > 0, nil
//}

func (this Decoders) Iterate(yield func(Decoder) bool) {

	for _, value := range this {

		for value2 := range value.Iterate {

			if !yield(value2) {
				return
			}
		}
	}
}
