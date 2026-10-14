package decoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterSource(decoder Decoder, component component.Component) (Decoder, bool) {

	result, ok, err := decoder.Filter(func(d Decoder) (bool, error) {
		return slices.Contains(d.Source(), component), nil
	})

	return result, ok && err == nil

}
