package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/http_server/errors"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type MultipartOption func(*Multipart)

func MultipartOptionAffixes(affixes [][2]rune) MultipartOption {

	return func(m *Multipart) {

		m.Affixes = data.NewHttpAffixes(affixes)
	}
}

func MultipartOptionMaxMemory(maxMemory int64) MultipartOption {

	return func(m *Multipart) {

		m.MaxMemory = maxMemory
	}
}

type Multipart struct {
	Affixes   *data.HttpAffixes
	MaxMemory int64

	ComposeDecoder[func(container.MapGetValue) error]
	ComposeIterateSelf[func(container.MapGetValue) error]
	ComposeIterateFromTyped[func(container.MapGetValue) error]
}

func NewMultipart(
	option ...MultipartOption,
) *Multipart {

	option = append([]MultipartOption{
		MultipartOptionAffixes([][2]rune{{'[', ']'}}),
		MultipartOptionMaxMemory(2 << 20 /* default to 2MB*/),
	}, option...)

	result := &Multipart{}
	result.ComposeDecoder.Decoder = result
	result.ComposeIterateSelf.Decoder = result
	result.ComposeIterateFromTyped.Decoder = result

	for _, opt := range option {
		opt(result)
	}

	return result
}

func (this *Multipart) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		content_type.Multipart,
	}
}

func (this *Multipart) Components() []component.Component {

	return []component.Component{
		component.Body,
	}
}

func (this *Multipart) Decode(
	req *http.Request,
	Data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

	err := req.ParseMultipartForm(this.MaxMemory)
	if err != nil {
		return Data, errors.NewMultipartError(err)
	}

	maps := make(map[string][]any, len(req.MultipartForm.File)+len(req.MultipartForm.Value))

	for key, values := range req.MultipartForm.Value {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}
	for key, values := range req.MultipartForm.File {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}

	accessors := data.NewHttpForm(this.Affixes, maps)

	return Data, Data(accessors)

}
