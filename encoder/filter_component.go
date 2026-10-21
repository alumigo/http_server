package encoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterComponent(encoder EncoderAny, component component.Component) (EncoderAny, bool) {

	result := Encoders{}

	for e := range encoder.IterateAny {

		if slices.Contains(e.Components(), component) {

			result = append(result, e)
		}
	}

	return result, len(result) > 0

}
