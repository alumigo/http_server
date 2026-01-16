package transaction

//type ExpectedError[Req any, Res any] struct {
//	TransactionT[Req, Res]
//	errors []error
//}
//
//func NewExpectedError[Req any, Res any](
//	transaction TransactionT[Req, Res],
//	errors []error,
//) *ExpectedError[Req, Res] {
//	return &ExpectedError[Req, Res]{
//		TransactionT: transaction,
//		errors:      errors,
//	}
//}
//
//func (e *ExpectedError[Req, Res]) Unwrap() any {
//
//	return e.TransactionT
//}
//
//func (e *ExpectedError[Req, Res]) Errors() []error {
//
//	return e.errors
//}
