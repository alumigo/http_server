package decoder

//
//import (
//	"gogon/http_server/body"
//	"gogon/http_server/request/parsed"
//	"net/http"
//)
//
//type QueryBind[Body body.Bindable] struct {
//	Query
//	parsables []conversion.Parsable
//}
//
//func NewQueryBind[Body body.Bindable](
//	Affixes [][2]rune,
//	parsables []conversion.Parsable,
//) (result *QueryBind[Body]) {
//
//	result = &QueryBind[Body]{
//		Query: NewQuery(Affixes),
//		parsables:     parsables,
//	}
//
//	return result
//}
//
//func (receiver *QueryBind[Body]) Decode(req *http.Request, body Body) (Body, error) {
//
//	accessors, err := receiver.Query.Decode(req)
//	if err != nil {
//		return body, err
//	}
//
//	result := parsed.NewParsed(req, receiver.parsables, accessors, receiver.reflection())
//	err = body.Bind(result)
//	return body, err
//}
