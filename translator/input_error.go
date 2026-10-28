package translator

import (
	"github.com/alumigo/errors/translator"
	"github.com/alumigo/http_server/errors"
	translator2 "github.com/alumigo/translator"
)

func NewInputError(message translator2.TranslatorAny) *translator.Unwrapper[*errors.Input] {

	return translator.NewUnwrapper[*errors.Input](message)
}
