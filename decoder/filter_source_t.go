package decoder

import (
	"slices"

	"github.com/alumigo/http_server/component"
)

func FilterSourceT[Target any](decoder DecoderT[Target], component component.Component) (DecoderT[Target], bool) {

	result, ok, err := decoder.FilterT(func(d DecoderT[Target]) (bool, error) {
		return slices.Contains(d.Source(), component), nil
	})

	return result, ok && err == nil

}
