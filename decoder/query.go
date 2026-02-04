package decoder

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
)

type Query struct {
	ComposeInitializeNoop[func(container.MapGetValue) error]
	affixes container.Affixes

	ComposeDecoder[func(container.MapGetValue) error]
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

	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}

	return result
}

func (receiver *Query) Source() component.Component {

	return component.Query
}

func (receiver *Query) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Query) DecodeT(
	req *http.Request,
	data func(container.MapGetValue) error,
) (
	func(container.MapGetValue) error,
	error,
) {

	maps := container.UrlValue(req.URL.Query())

	accessors := container.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)
}
