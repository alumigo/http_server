package decoder

//
//import (
//	io2 "io"
//	"net/http"
//
//	"github.com/aeralia/http_server/component"
//	"github.com/aeralia/value/container"
//	"github.com/elnormous/contenttype"
//)
//
//type JsonV2 struct {
//}
//
//func NewJsonV2() *JsonV2 {
//
//	result := &JsonV2{}
//
//	return result
//}
//
//func (receiver *JsonV2) ContentTypes() []contenttype.MediaType {
//
//	return []contenttype.MediaType{
//		contenttype.NewMediaType("application/json"),
//	}
//}
//
//func (receiver *JsonV2) Source() component.Component {
//
//	return component.Body
//}
//
//func (receiver *JsonV2) Decode(req *http.Request, data container.Set) (container.Set, error) {
//
//	bytes, err := io2.ReadAll(req.Body)
//	if err != nil {
//		return nil, err
//	}
//
//	src, err := container.NewJson(bytes)
//	if err != nil {
//		return nil, err
//	}
//
//	err = data.Set(src)
//	return data, err
//}
