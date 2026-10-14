package encoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterComponent(encoder Encoder, component component.Component) (Encoder, bool) {

	result := Encoders{}

	//iter.Seq2()

	for e := range encoder.Iterate {

		if slices.Contains(e.Components(), component) {

			result = append(result, e)
		}
	}

	return result, len(result) > 0

}
