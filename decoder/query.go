package decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Query struct {
	ComposeInitializeNoop[func(container.KeyValueGetter) error]
	affixes container.Affixes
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

func (receiver *Query) Source() component.Component {

	return component.Query
}

func (receiver *Query) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Query) Decode(
	req *http.Request,
	data func(container.KeyValueGetter) error,
) (
	func(container.KeyValueGetter) error,
	error,
) {

	maps := container.UrlValue(req.URL.Query())

	accessors := container.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)
}
