package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Query struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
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
	}

	return result
}

func (receiver *Query) Source() http_server_component.Component {

	return http_server_component.Query
}

func (receiver *Query) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Query) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (
	func(accessor.KeyValue) error,
	error,
) {

	maps := accessor.UrlValue(req.URL.Query())

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)
}
