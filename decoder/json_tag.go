package decoder

//
//import (
//	"gogon/http_server/conversion"
//	"gogon/reflection"
//	"net/http"
//)
//
//type JsonTag[Body any] struct {
//	reflection reflection.reflection
//	JsonAccessor
//}
//
//func NewJsonTag[Body any](
//	tag string,
//	parsers []conversion.Convertable,
//) *JsonTag[Body] {
//
//	ref, ok := reflection.AutoType[Body](tag, parsers)
//	if !ok {
//		panic("CANNOT Build reflection tree for Body")
//	}
//
//	return &JsonTag[Body]{
//		reflection: ref,
//	}
//}
//
//func (this *JsonTag[Body]) Decode(req *http.Request, target Body) (Body, error) {
//
//	Accessor, err := this.JsonAccessor.Decode(req)
//	if err != nil {
//		return target, err
//	}
//
//	result, err := this.reflection.AssignValue(target, Accessor)
//	if err != nil {
//		return target, err
//	}
//
//	return result.(Body), nil
//
//}
