package decoder

import (
	"net/http"

	"github.com/alumigo/errors"
)

func DecodeFromTyped[Target any](
	decoder interface {
		Decode(*http.Request, Target) (Target, error)
	},
	req *http.Request,
	data any,
) (any, error) {

	asserted, ok := data.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), data)
	}

	return decoder.Decode(req, asserted)

}
