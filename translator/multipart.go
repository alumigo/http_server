package translator

import (
	"github.com/alumigo/http_server/errors"
	"github.com/alumigo/translator"
	"golang.org/x/text/language"
)

type Multipart struct {
	translator.ComposeFromAny[*errors.Multipart, any]
}

func NewMultipart() *Multipart {

	result := &Multipart{}
	result.ComposeFromAny.Translator = result
	return result
}

func (this *Multipart) Translate(e *errors.Multipart, _ []language.Tag) (any, bool, error) {

	return "Invalid multipart/form-data data", true, nil

}
