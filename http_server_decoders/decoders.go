package http_server_decoders

//
//import (
//	"github.com/aeralia/errors/errorss"
//	"github.com/aeralia/http_server/http_server_decoder"
//	"github.com/elnormous/contenttype"
//	"github.com/samber/lo"
//	"net/http"
//)
//
//type Decoders[Target any] []decoder.Decoder[Target]
//
//func (this Decoders[Target]) Initialize(t Target) error {
//
//	var errs []error
//
//	for _, val := range this {
//
//		errs = append(errs, val.Initialize(t))
//	}
//
//	return errorss.NewErrors(errs)
//}
//
//func (this Decoders[Target]) ContentTypes() []contenttype.MediaType {
//
//	return lo.FlatMap(this, func(item decoder.Decoder[Target], _ int) []contenttype.MediaType {
//		return item.ContentTypes()
//	})
//}
//
//func (this Decoders[Target]) Decode(req *http.Request, target Target) (Target, error) {
//
//	for _, parser := range this {
//
//		var err error
//		target, err = parser.Decode(req, target)
//		if err != nil {
//			return target, err
//		}
//	}
//
//	return target, nil
//}
