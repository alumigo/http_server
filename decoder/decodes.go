package decoder

import (
	"net/http"

	"github.com/alumigo/errors"
	errors2 "github.com/alumigo/http_server/errors"
)

func Decodes[Target any](decoders []Decoder[Target], req *http.Request, target Target) (Target, error) {

	errs := map[any]error{}
	var err error

	for _, parser := range decoders {

		target, err = parser.Decode(req, target)
		if err != nil {
			errs[parser.Component()] = err
		}
	}

	return target, errors2.NewInputOrNil(errors.NewMapOrNil(errs))
}
