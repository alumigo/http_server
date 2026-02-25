package handler_error

//type Std[TransformerSchema any] struct {
//	handler  handler.HandlerT[error, TransformerSchema]
//	response response.ResponseT[TransformerSchema]
//}
//
//func NewStd[TransformerSchema any](
//	handler handler.HandlerT[error, TransformerSchema],
//	response response.ResponseT[TransformerSchema],
//) *Std[TransformerSchema] {
//
//	return &Std[TransformerSchema]{
//		handler:  handler,
//		response: response,
//	}
//}
//
//func (this *Std[TransformerSchema]) HandlerT() handler.HandlerT[error, TransformerSchema] {
//
//	return this.handler
//}
//func (this *Std[TransformerSchema]) ResponseT() response.ResponseT[TransformerSchema] {
//
//	return this.response
//}
