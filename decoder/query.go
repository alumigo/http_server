package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Query struct {
	ComposeInitializeNoop[func(value.KeyValue) error]
	affixes value.Affixes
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
	data func(value.KeyValue) error,
) (
	func(value.KeyValue) error,
	error,
) {

	maps := value.UrlValue(req.URL.Query())

	accessors := value.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)
}
