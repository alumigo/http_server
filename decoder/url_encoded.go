package decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
	"net/http"
)

const UrlEncodedType = "application/x-www-form-urlencoded"

var urlEncodedContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType(UrlEncodedType),
}

type UrlEncoded struct {
	ComposeInitializeNoop[func(container.KeyValueGetter) error]
	affixes container.Affixes
}

func NewUrlEncodedDefault() *UrlEncoded {
	return NewUrlEncoded([][2]rune{{'[', ']'}})
}

func NewUrlEncoded(
	affixes [][2]rune,
) *UrlEncoded {
	result := &UrlEncoded{
		affixes: affixes,
	}

	return result
}

func (receiver *UrlEncoded) ContentTypes() []contenttype.MediaType {

	return urlEncodedContentTypes
}

func (receiver *UrlEncoded) Source() component.Component {

	return component.Body
}

func (receiver *UrlEncoded) Decode(
	req *http.Request,
	data func(container.KeyValueGetter) error,
) (func(container.KeyValueGetter) error, error) {

	err := req.ParseForm()
	if err != nil {
		return data, err
	}

	maps := container.UrlValue(req.PostForm)

	accessors := container.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)

}
