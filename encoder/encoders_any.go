package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type EncodersAny []EncoderAny

func (this EncodersAny) Components() []component.Component {

	results := make([]component.Component, 0, len(this))

	for _, item := range this {
		results = append(results, item.Components()...)
	}

	return results
}

func (this EncodersAny) ContentTypes() (result []contenttype.MediaType) {

	for _, encoder := range this {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

func (this EncodersAny) EncodeAny(parameter Parameter[any]) error {

	for _, value := range this {
		err := value.EncodeAny(parameter)
		if err != nil {
			return err
		}
	}
	return nil

}

func (this EncodersAny) IterateAny(yield func(EncoderAny) bool) {

	for _, value := range this {

		for value2 := range value.IterateAny {

			if !yield(value2) {
				return
			}
		}
	}
}
