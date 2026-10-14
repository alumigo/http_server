package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type EncodersT[Type any] []EncoderT[Type]

func (this EncodersT[Type]) Components() []component.Component {

	results := make([]component.Component, 0, len(this))

	for _, item := range this {
		results = append(results, item.Components()...)
	}

	return results
}

func (this EncodersT[Type]) ContentTypes() (result []contenttype.MediaType) {

	for _, encoder := range this {

		result = append(result, encoder.ContentTypes()...)
	}

	return result
}

//
//func (this EncodersT[Target]) FilterT(fn func(EncoderT[Target]) (bool, error)) (EncoderT[Target], bool, error) {
//
//	results := make(EncodersT[Target], 0, len(this))
//
//	for _, value := range this {
//
//		result, ok, err := value.FilterT(fn)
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
//
//func (this EncodersT[Target]) Filter(fn func(Encoder) (bool, error)) (Encoder, bool, error) {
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

func (this EncodersT[Target]) EncodeT(parameter Parameter[Target]) error {

	for _, value := range this {
		err := value.EncodeT(parameter)
		if err != nil {
			return err
		}
	}
	return nil

}
func (this EncodersT[Target]) Encode(parameter Parameter[any]) error {

	for _, value := range this {
		err := value.Encode(parameter)
		if err != nil {
			return err
		}
	}
	return nil

}

func (this EncodersT[Target]) Iterate(yield func(Encoder) bool) {

	this.IterateT(func(e EncoderT[Target]) bool {
		return yield(e)
	})
}

func (this EncodersT[Target]) IterateT(yield func(EncoderT[Target]) bool) {

	for _, value := range this {

		for value2 := range value.IterateT {

			if !yield(value2) {
				return
			}
		}
	}
}

//
//func (receiver EncodersT[Type]) Filter(filter func(v EncoderT[Type]) bool) EncodersT[Type] {
//
//	return arrutil.Filter(receiver, filter)
//}

//func (this EncodersT[Type]) FilterContentType(request ContentTypesContainer) EncodersT[Type] {
//
//	return this.Filter(func(v EncoderT[Type]) bool {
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
