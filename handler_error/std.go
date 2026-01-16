package handler_error

//type Std[Res any] struct {
//	handler  handler.HandlerT[error, Res]
//	response response.ResponseT[Res]
//}
//
//func NewStd[Res any](
//	handler handler.HandlerT[error, Res],
//	response response.ResponseT[Res],
//) *Std[Res] {
//
//	return &Std[Res]{
//		handler:  handler,
//		response: response,
//	}
//}
//
//func (this *Std[Res]) HandlerT() handler.HandlerT[error, Res] {
//
//	return this.handler
//}
//func (this *Std[Res]) ResponseT() response.ResponseT[Res] {
//
//	return this.response
//}
