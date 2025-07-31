package http_server_handler_error

import (
	"context"
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/i18n/language"
	"github.com/aeralia/wrapper"
)

type GenericLanguage[Out any] struct {
	languages *i18n_language.Map[func(error, Out) Out]
}

func NewGenericLanguage[Out any](
	languages *i18n_language.Map[func(error, Out) Out],
) *GenericLanguage[Out] {

	return &GenericLanguage[Out]{
		languages: languages,
	}
}

func (receiver *GenericLanguage[Out]) Status() int {

	return 500
}

func (receiver *GenericLanguage[Out]) Handle(
	ctx context.Context,
	in error,
	out Out,
) (Out, error) {

	errorLanguage, ok := wrapper.Unwraps[http_server_body.ErrorLanguage](in)
	if ok {
		lang := errorLanguage.Language()
		in = errorLanguage.Unwrap()
		handler := receiver.languages.Get(lang)
		return handler(in, out), nil
	}

	handler := receiver.languages.Default()
	return handler(in, out), nil

}
