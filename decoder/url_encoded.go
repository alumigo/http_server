package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

const UrlEncodedType = "application/x-www-form-urlencoded"

var urlEncodedContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType(UrlEncodedType),
}

type UrlEncoded struct {
	ComposeInitializeNoop[func(value.KeyValue) error]
	affixes value.Affixes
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
	data func(value.KeyValue) error,
) (func(value.KeyValue) error, error) {

	err := req.ParseForm()
	if err != nil {
		return data, err
	}

	maps := value.UrlValue(req.PostForm)

	accessors := value.FromFormValue(receiver.affixes, maps)

	return data, data(accessors)

}
