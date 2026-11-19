package encoder

//import (
//	"slices"
//
//	"github.com/alumigo/http_server/component"
//)
//
//func FilterComponentAny(encoder EncoderAny, component component.Component) (EncoderAny, bool) {
//
//	result := EncodersAny{}
//
//	for e := range encoder.IterateAny {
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
