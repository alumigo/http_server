package encoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterComponentT[Target any](encoder EncoderT[Target], component component.Component) (EncoderT[Target], bool) {

	result := EncodersT[Target]{}

	for e := range encoder.IterateT {

		if slices.Contains(e.Components(), component) {

			result = append(result, e)
		}
	}

	return result, len(result) > 0

}
