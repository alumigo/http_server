package transaction_error

//
//import (
//	"github.com/IBM/fp-go/function"
//	function2 "github.com/alumigo/function"
//	"github.com/alumigo/http_server/decoder"
//	encoder2 "github.com/alumigo/http_server/encoder"
//	"github.com/alumigo/http_server/errors"
//	"github.com/alumigo/http_server/transaction_error/handler"
//)
//
//func NewMultipart() TransactionError[struct{}, map[string]any, error] {
//
//	return NewMultipartMessage("Invalid multipart/form-data data")
//}
//
//func NewMultipartMessage(message string) TransactionError[struct{}, map[string]any, error] {
//
//	return NewStandard[struct{}, map[string]any, error, any](
//		400,
//		function.Constant(struct{}{}),
//		decoder.NewNoop[struct{}](),
//
//		function2.MakeMap[string, any],
//		encoder2.NewJsonNative[map[string]any](),
//
//		func(p *handler.ParameterS[struct{}, map[string]any, error]) (bool, error) {
//
//			_, ok := errors.IsMultipart(p.Error)
//			if ok {
//				p.Response["error"] = message
//				return true, nil
//			}
//
//			return false, nil
//
//		},
//	)
//}
