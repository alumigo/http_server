package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type UrlEncoded struct {
	//ComposeInitializeNoop
	affixes *data.HttpAffixes

	ComposeDecoder[func(container.MapGetValue) error]
	ComposeContentTypes
	ComposeIterateSelf[func(container.MapGetValue) error]
	ComposeIterateFromTyped[func(container.MapGetValue) error]
}

func NewUrlEncodedDefault() *UrlEncoded {
	return NewUrlEncoded([][2]rune{{'[', ']'}})
}

func NewUrlEncoded(
	affixes [][2]rune,
) *UrlEncoded {
	result := &UrlEncoded{
		affixes: data.NewHttpAffixes(affixes),
	}

	result.ComposeDecoder.DecoderT = result
	result.ComposeIterateSelf.DecoderT = result
	result.ComposeIterateFromTyped.DecoderT = result

	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.UrlEncoded,
	}

	return result
}

func (receiver *UrlEncoded) Components() []component.Component {

	return []component.Component{component.Body}
}

func (receiver *UrlEncoded) DecodeT(
	//rr Request,
	req *http.Request,
	Data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

	err := req.ParseForm()
	if err != nil {
		return Data, err
	}

	maps := data.UrlValue(req.PostForm)

	accessors := data.NewHttpFrom2Map(receiver.affixes, maps)

	return Data, Data(accessors)

}
