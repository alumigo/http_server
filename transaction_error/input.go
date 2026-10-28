package transaction_error

import (
	function2 "github.com/alumigo/function"
	decoder2 "github.com/alumigo/http_binder/decoder"
	request2 "github.com/alumigo/http_binder/request"
	encoder2 "github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/request"
	"github.com/alumigo/http_server/response"
	"github.com/alumigo/http_server/transaction_error/handler"
	translator3 "github.com/alumigo/http_server/translator"
	translator2 "github.com/alumigo/translator"
)

func NewInputError(handlers translator2.TranslatorAny) TransactionError[request2.HeaderLanguage, map[string]any, error] {

	input := translator3.NewInputError(handlers)

	return NewStandard[request2.HeaderLanguage, map[string]any, error](
		request.NewStandardHandler[request2.HeaderLanguage](
			request2.NewHeaderLanguage,
			decoder2.Header[request2.HeaderLanguage](),
		),
		response.NewStandard[map[string]any](
			400,
			function2.MakeMap[string, any],
			encoder2.NewJsonNative[map[string]any](),
		),
		func(p *handler.Param[request2.HeaderLanguage, map[string]any, error]) (ok bool, err error) {

			p.Response["error"], ok, err = input.TranslateAny(p.Error, p.Request.AcceptLanguage)
			return ok, err

		},
	)
}
