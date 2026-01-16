package decoder

import (
	"net/http"

	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type MultipartOpt func(*Multipart)

func MultipartOptAffixes(affixes [][2]rune) MultipartOpt {
	return func(m *Multipart) {
		m.Affixes = affixes
	}
}
func MultipartOptMaxMemory(maxMemory int64) MultipartOpt {
	return func(m *Multipart) {
		m.MaxMemory = maxMemory
	}
}

var multipartContentTypes = []contenttype.MediaType{
	contenttype.NewMediaType("multipart/form-data"),
}

type Multipart struct {
	ComposeInitializeNoop[func(container.KeyValueGetter) error]

	Affixes   container.Affixes
	MaxMemory int64

	ComposeDecoder[func(container.KeyValueGetter) error]
}

func NewMultipart(
	option ...MultipartOpt,
) *Multipart {

	option = append([]MultipartOpt{
		MultipartOptAffixes([][2]rune{{'[', ']'}}),
		MultipartOptMaxMemory(32 << 20),
	}, option...)

	result := &Multipart{}
	result.ComposeDecoder = ComposeDecoder[func(container.KeyValueGetter) error]{
		result,
	}

	for _, opt := range option {
		opt(result)
	}

	return result
}

func (receiver *Multipart) ContentTypes() []contenttype.MediaType {

	return multipartContentTypes
}

func (receiver *Multipart) Source() component.Component {

	return component.Body
}

func (receiver *Multipart) DecodeT(
	req *http.Request,
	data func(container.KeyValueGetter) error,
) (func(container.KeyValueGetter) error, error) {

	err := req.ParseMultipartForm(receiver.MaxMemory)

	if err != nil {
		return data, err
	}

	maps := make(map[string][]any, len(req.MultipartForm.File)+len(req.MultipartForm.Value))

	for key, values := range req.MultipartForm.Value {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}
	for key, values := range req.MultipartForm.File {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}

	accessors := container.FromFormValue(receiver.Affixes, maps)

	return data, data(accessors)

}
