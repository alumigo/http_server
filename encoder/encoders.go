package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type Encoders []Encoder

func (this Encoders) Components() []component.Component {

	results := make([]component.Component, 0, len(this))

	for _, item := range this {
		results = append(results, item.Components()...)
	}

	return results
}

func (this Encoders) ContentTypes() (result []contenttype.MediaType) {

	for _, encoder := range this {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

//
//func (this Encoders) Filter(fn func(Encoder) (bool, error)) (Encoder, bool, error) {
//
//	results := make(Encoders, 0, len(this))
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

func (this Encoders) Encode(parameter Parameter[any]) error {

	for _, value := range this {
		err := value.Encode(parameter)
		if err != nil {
			return err
		}
	}
	return nil

}

func (this Encoders) Iterate(yield func(Encoder) bool) {

	for _, value := range this {

		for value2 := range value.Iterate {

			if !yield(value2) {
				return
			}
		}
	}
}

//
//func (receiver Encoders[Type]) Filter(filter func(v EncoderT[Type]) bool) Encoders[Type] {
//
//	return arrutil.Filter(receiver, filter)
//}

//func (receiver Encoders[Type]) FilterContentType(request ContentTypesContainer) Encoders[Type] {
//
//	return receiver.Filter(func(v EncoderT[Type]) bool {
//
//		for _, ctype := range v.ContentTypes() {
//
//			if ctype.MatchesAny(request.ContentTypes()...) {
//				return true
//			}
//		}
//
//		return false
//	})
//}
