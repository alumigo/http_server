package formdecoder

import (
	"github.com/amerium/form/v6"
)

func Any[Argument any, Result any](
	handler func(key string, args Argument) (Result, error),
) form.DecodeFunc[Argument] {

	return func(s string, argument Argument) (interface{}, error) {

		return handler(s, argument)
	}
}
