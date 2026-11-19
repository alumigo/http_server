package decoder

//
//import (
//	"net/http"
//
//	"github.com/alumigo/http_server/component"
//	"github.com/elnormous/contenttype"
//)
//
//type Noop[Type any] struct {
//	ComposeDecoder[Type]
//	//ComposeIterateSelf[Type]
//	//ComposeIterateFromTyped[Type]
//}
//
//func NewNoop[Type any]() (result *Noop[Type]) {
//
//	result = &Noop[Type]{}
//	//result.ComposeIterateSelf.Decoder = result
//	//result.ComposeIterateFromTyped.Decoder = result
//	result.ComposeDecoder.Decoder = result
//	return result
//}
//
//func (receiver *Noop[Type]) Component() component.Component {
//
//	return nil
//}
//
//func (receiver *Noop[Type]) ContentTypes() []contenttype.MediaType {
//
//	return nil
//}
//
//func (receiver *Noop[Type]) Decode(
//	req *http.Request,
//	data Type,
//) (
//	Type,
//	error,
//) {
//
//	return data, nil
//}
