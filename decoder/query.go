package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type Query struct {
	ComposeInitializeNoop
	affixes *data.HttpAffixes

	ComposeDecoder[func(container.MapGetValue) error]
}

func NewQueryDefault() (result *Query) {

	return NewQuery([][2]rune{{'[', ']'}})
}

func NewQuery(
	affixes [][2]rune,
) (result *Query) {

	result = &Query{
		affixes: data.NewHttpAffixes(affixes),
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
	Data func(container.MapGetValue) error,
) (
	func(container.MapGetValue) error,
	error,
) {

	maps := data.UrlValue(req.URL.Query())

	accessors := data.NewHttpFrom2Map(receiver.affixes, maps)

	return Data, Data(accessors)
}
