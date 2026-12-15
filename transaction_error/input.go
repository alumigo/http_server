package transaction_error

import (
	"github.com/IBM/fp-go/function"
	function2 "github.com/alumigo/function"
	decoder2 "github.com/alumigo/http_binder/decoder"
	request2 "github.com/alumigo/http_binder/request"
	"github.com/alumigo/http_server/decoder"
	encoder2 "github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction_error/handler"
	translator3 "github.com/alumigo/http_server/translator"
	translator2 "github.com/alumigo/translator"
	"golang.org/x/text/language"
)

func NewInputError(
	handlers translator2.TranslatorAny,
) TransactionError[request2.HeaderLanguage, map[string]any, error] {

	input := translator3.NewInputError(handlers)

	return NewStandard[request2.HeaderLanguage, map[string]any, error](
		400,

		request2.NewHeaderLanguage,
		[]decoder.Decoder[request2.HeaderLanguage]{
			decoder2.Header[request2.HeaderLanguage](),
		},

		function2.MakeMap[string, any],
		[]encoder2.Encoder[map[string]any]{
			encoder2.NewJsonNative[map[string]any](),
		},

		func(p *handler.ParameterS[request2.HeaderLanguage, map[string]any, error]) (ok bool, err error) {

			p.Response["code"] = "INVALID_INPUT"
			p.Response["message"] = "Invalid input"
			p.Response["error"], ok, err = input.TranslateAny(p.Error, p.Request.AcceptLanguage)

			return ok, err

		},
	)
}

func NewInputErrorEnglish(
	handlers translator2.TranslatorAny,
) TransactionError[struct{}, map[string]any, error] {

	input := translator3.NewInputError(handlers)

	return NewStandard[struct{}, map[string]any, error, any](
		400,
		function.Constant(struct{}{}),
		//decoder.NewNoop[struct{}](),
		nil,
		function2.MakeMap[string, any],
		[]encoder2.Encoder[map[string]any]{
			encoder2.NewJsonSonicDefault[map[string]any](),
		},
		func(p *handler.ParameterS[struct{}, map[string]any, error]) (ok bool, err error) {

			p.Response["code"] = "INVALID_INPUT"
			p.Response["message"] = "Invalid input"
			p.Response["error"], ok, err = input.TranslateAny(p.Error, []language.Tag{language.English})

			return ok, err

		},
	)
}
