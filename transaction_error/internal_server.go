package transaction_error

import (
	"net/http"

	"github.com/IBM/fp-go/function"
	function2 "github.com/alumigo/function"
	encoder2 "github.com/alumigo/http_server/encoder"
	"github.com/alumigo/http_server/transaction_error/handler"
)

func InternalServer(logger func(*http.Request, error)) TransactionError[struct{}, map[string]any, error] {

	return NewStandard[struct{}, map[string]any, error](
		500,

		function.Constant(struct{}{}),
		//decoder.NewNoop[struct{}](),
		nil,
		function2.MakeMap[string, any],
		[]encoder2.Encoder[map[string]any]{
			encoder2.NewJsonNative[map[string]any](),
		},

		func(h *handler.ParameterS[struct{}, map[string]any, error]) (bool, error) {

			logger(h.RequestHttp, h.Error)
			h.Response["error"] = "Internal Server Error"

			return true, nil
		},
	)
}
