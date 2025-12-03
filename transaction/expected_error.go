package transaction

//type ExpectedError[Req any, Res any] struct {
//	Transaction[Req, Res]
//	errors []error
//}
//
//func NewExpectedError[Req any, Res any](
//	transaction Transaction[Req, Res],
//	errors []error,
//) *ExpectedError[Req, Res] {
//	return &ExpectedError[Req, Res]{
//		Transaction: transaction,
//		errors:      errors,
//	}
//}
//
//func (e *ExpectedError[Req, Res]) Unwrap() any {
//
//	return e.Transaction
//}
//
//func (e *ExpectedError[Req, Res]) Errors() []error {
//
//	return e.errors
//}
