package encoder

//import (
//	"slices"
//
//	"github.com/alumigo/http_server/component"
//)
//
//func FilterComponent[Target any](encoder Encoder[Target], component component.Component) (Encoder[Target], bool) {
//
//	result := Encoders[Target]{}
//
//	for e := range encoder.Iterate {
//
//		if slices.Contains(e.Components(), component) {
//
//			result = append(result, e)
//		}
//	}
//
//	return result, len(result) > 0
//
//}
