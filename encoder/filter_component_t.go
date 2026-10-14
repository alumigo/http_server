package encoder

//import (
//	"slices"
//
//	"github.com/alumigo/http_server/component"
//)
//
//func FilterComponentT[Target any](Encoder EncoderT[Target], component component.Component) (EncoderT[Target], bool) {
//
//	result, ok, err := Encoder.FilterT(func(d EncoderT[Target]) (bool, error) {
//		return slices.Contains(d.Components(), component), nil
//	})
//
//	return result, ok && err == nil
//
//}
