package http_server_decoder

import (
	"github.com/aeralia/http_server/http_server_source"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Query struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
	//http_server_source.Source
	//ComposeForSource[func(accessor.KeyValue) error]
	affixes accessor.Affixes
}

func NewQueryDefault() (result *Query) {

	return NewQuery([][2]rune{{'[', ']'}})
}
func NewQuery(
	affixes [][2]rune,
) (result *Query) {

	result = &Query{
		affixes: affixes,
		//Source:  http_server_source.Query,
	}
	//result.ComposeSourceStatic = NewComposeSourceStatic[func(accessor.KeyValue) error](http_server_source.Query, result)
	//result.ComposeForSource = NewComposeSourceFor[func(accessor.KeyValue) error](result)

	return result
}

func (receiver *Query) Source() http_server_source.Source {

	return http_server_source.Query
}

//func (receiver *Query) Source() []http_server_source.Source {
//
//	return []http_server_source.Source{
//		http_server_source.Query,
//	}
//}

func (receiver *Query) ContentTypes() []contenttype.MediaType {

	return nil
}

//func (receiver *Query) Initialize(target func(accessor.KeyValue) error) {
//
//}

func (receiver *Query) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (
	func(accessor.KeyValue) error,
	error,
) {

	maps := accessor.UrlValue(req.URL.Query())

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	//result := parsed.NewResult(req, accessors, receiver.reflection())

	return data, data(accessors)
}
