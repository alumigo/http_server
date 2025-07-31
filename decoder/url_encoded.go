package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

const UrlEncodedType = "application/x-www-form-urlencoded"

var urlEncodedContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType(UrlEncodedType),
}

type UrlEncoded struct {
	ComposeInitializeNoop[func(accessor.KeyValue) error]
	affixes accessor.Affixes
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

func (receiver *UrlEncoded) Source() http_server_component.Component {

	return http_server_component.Body
}

func (receiver *UrlEncoded) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (func(accessor.KeyValue) error, error) {

	err := req.ParseForm()
	if err != nil {
		return data, err
	}

	maps := accessor.UrlValue(req.PostForm)

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)

}
