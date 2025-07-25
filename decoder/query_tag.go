package decoder

//
//import (
//	"gogon/reflection"
//	"gogon/reflection/parser"
//	"net/http"
//)
//
//type QueryTag[Body any] struct {
//	Query
//	reflection reflection.reflection
//}
//
//func NewQueryTag[Body any](
//	Affixes [][2]rune,
//	tag string,
//	parsers parser.Reflects,
//) (result *QueryTag[Body]) {
//
//	ref, ok := reflection.AutoType[Body](tag, parsers)
//	if !ok {
//		panic("CANNOT Build reflection tree for Body")
//	}
//
//	return &QueryTag[Body]{
//		Query: NewQuery(Affixes),
//		reflection:    ref,
//	}
//}
//
//func (receiver *QueryTag[Body]) Decode(req *http.Request, body Body) (Body, error) {
//
//	accessors, err := receiver.Query.Decode(req)
//	if err != nil {
//		return body, err
//	}
//
//	result, err := receiver.reflection.AssignValue(body, accessors)
//	if err != nil {
//		return body, err
//	}
//	return result.(Body), nil
//}
