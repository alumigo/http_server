package transaction

//type ExpectedError[Req any, TransformerSchema any] struct {
//	TransactionT[Req, TransformerSchema]
//	errors []error
//}
//
//func NewExpectedError[Req any, TransformerSchema any](
//	transaction TransactionT[Req, TransformerSchema],
//	errors []error,
//) *ExpectedError[Req, TransformerSchema] {
//	return &ExpectedError[Req, TransformerSchema]{
//		TransactionT: transaction,
//		errors:      errors,
//	}
//}
//
//func (e *ExpectedError[Req, TransformerSchema]) Unwrap() any {
//
//	return e.TransactionT
//}
//
//func (e *ExpectedError[Req, TransformerSchema]) Errors() []error {
//
//	return e.errors
//}
