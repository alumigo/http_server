package decoder

//
//import (
//	"gogon/http_server/body"
//	"gogon/http_server/conversion"
//	"gogon/http_server/request/parsed"
//	"net/http"
//)
//
//type JsonBind[Body body.Bindable] struct {
//	parsables []conversion.Convertable
//	JsonAccessor
//}
//
//func NewJsonBind[Body body.Bindable](
//	parsables []conversion.Convertable,
//) *JsonBind[Body] {
//	return &JsonBind[Body]{
//		parsables: parsables,
//	}
//}
//
//func (this *JsonBind[Body]) Decode(req *http.Request, target Body) (Body, error) {
//
//	Accessor, err := this.JsonAccessor.Decode(req)
//	if err != nil {
//		return target, err
//	}
//
//	result := parsed.NewParsed(req, this.parsables, Accessor, this.reflection())
//	err = target.Bind(result)
//	return target, err
//}
