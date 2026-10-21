package encoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterComponentT[Target any](encoder Encoder[Target], component component.Component) (Encoder[Target], bool) {

	result := EncodersT[Target]{}

	for e := range encoder.Iterate {

		if slices.Contains(e.Components(), component) {

			result = append(result, e)
		}
	}

	return result, len(result) > 0

}
