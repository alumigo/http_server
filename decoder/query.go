package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	"github.com/aeralia/http_server/io"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

type Query struct {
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

func (receiver *Query) Type() types.Type {

	return types.Query
}

func (receiver *Query) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Query) Decode(req *http.Request, data io.Input[accessor.Value]) (io.Input[accessor.Value], error) {

	maps := accessor.UrlValue(req.URL.Query())

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	//result := parsed.NewResult(req, accessors, receiver.reflection())

	err := data.Input(accessors)

	return data, err
}
