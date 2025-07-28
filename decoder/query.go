package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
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

func (receiver *Query) Initialize(target accessor.TSet[accessor.KeyValue]) {

}

func (receiver *Query) Decode(req *http.Request, data accessor.TSet[accessor.KeyValue]) (accessor.TSet[accessor.KeyValue], error) {

	maps := accessor.UrlValue(req.URL.Query())

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	//result := parsed.NewResult(req, accessors, receiver.reflection())

	err := data.Set(accessors)

	return data, err
}
