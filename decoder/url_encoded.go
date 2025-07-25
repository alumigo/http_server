package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	"github.com/aeralia/http_server/io"
	accessor "github.com/aeralia/value/value"
	"github.com/elnormous/contenttype"
	"net/http"
)

const UrlEncodedType = "application/x-www-form-urlencoded"

type UrlEncoded struct {
	affixes accessor.Affixes
}

func NewUrlEncodedDefault() *UrlEncoded {
	return NewUrlEncoded([][2]rune{{'[', ']'}})
}

func NewUrlEncoded(
	affixes [][2]rune,
) *UrlEncoded {
	return &UrlEncoded{
		affixes: affixes,
	}
}

func (receiver *UrlEncoded) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		contenttype.NewMediaType(UrlEncodedType),
	}
}

func (receiver *UrlEncoded) Type() types.Type {

	return types.Body
}

func (receiver *UrlEncoded) Decode(req *http.Request, data io.Input[accessor.Value]) (io.Input[accessor.Value], error) {

	err := req.ParseForm()
	if err != nil {
		return data, err
	}

	maps := accessor.UrlValue(req.PostForm)

	accessors := accessor.FromFormValue(receiver.affixes, maps)

	//result := parsed.NewResult(req, accessors, receiver.reflection())

	err = data.Input(accessors)

	return data, err

}
