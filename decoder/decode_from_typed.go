package decoder

import (
	"net/http"

	"github.com/alumigo/errors"
)

func DecodeFromTyped[Target any](decoder DecoderT[Target], r *http.Request, a any) (any, error) {

	asserted, ok := a.(Target)
	if !ok {
		return asserted, errors.NewTypeFromValue(*new(Target), a)
	}

	return decoder.DecodeT(r, asserted)

}
