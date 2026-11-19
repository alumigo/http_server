package decoder

//
//import (
//	"net/http"
//
//	"github.com/alumigo/errors"
//	"github.com/alumigo/http_server/component"
//
//	errors2 "github.com/alumigo/http_server/errors"
//	"github.com/elnormous/contenttype"
//	"github.com/samber/lo"
//)
//
//type Decoders[Target any] []Decoder[Target]
//
//func (this Decoders[Target]) ContentTypes() []contenttype.MediaType {
//
//	return lo.FlatMap(this, func(item Decoder[Target], _ int) []contenttype.MediaType {
//		return item.ContentTypes()
//	})
//}
//
//func (this Decoders[Target]) Components() []component.Component {
//
//	results := make([]component.Component, 0, len(this))
//
//	for _, item := range this {
//		results = append(results, item.Components()...)
//	}
//
//	return results
//}
//
//func (this Decoders[Target]) DecodeAny(r *http.Request, a any) (any, error) {
//
//	return DecodeFromTyped[Target](this, r, a)
//
//}
//
//func (this Decoders[Target]) Decode(req *http.Request, target Target) (Target, error) {
//
//	errs := map[any]error{}
//	for _, parser := range this {
//
//		var err error
//		target, err = parser.Decode(req, target)
//		if err != nil {
//			for _, source := range parser.Components() {
//				errs[source] = err
//			}
//		}
//	}
//
//	return target, errors2.NewInput(errors.NewMap(errs))
//}

//func (this Decoders[Target]) IterateAny(yield func(DecoderAny) bool) {
//
//	this.Iterate(func(e Decoder[Target]) bool {
//		return yield(e)
//	})
//}

//func (this Decoders[Target]) Iterate(yield func(Decoder[Target]) bool) {
//
//	for _, value := range this {
//
//		for value2 := range value.Iterate {
//
//			if !yield(value2) {
//				return
//			}
//		}
//	}
//}
