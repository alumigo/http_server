package http_server_decoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
	"net/http"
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
	ComposeInitializeNoop[func(value.KeyValue) error]

	Affixes   value.Affixes
	MaxMemory int64
}

func NewMultipart(
	option ...MultipartOpt,
) *Multipart {

	option = append([]MultipartOpt{
		MultipartOptAffixes([][2]rune{{'[', ']'}}),
		MultipartOptMaxMemory(32 << 20),
	}, option...)

	result := &Multipart{}

	for _, opt := range option {
		opt(result)
	}

	return result
}

func (receiver *Multipart) ContentTypes() []contenttype.MediaType {

	return multipartContentTypes
}

func (receiver *Multipart) Source() http_server_component.Component {

	return http_server_component.Body
}

func (receiver *Multipart) Decode(
	req *http.Request,
	data func(value.KeyValue) error,
) (func(value.KeyValue) error, error) {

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

	accessors := value.FromFormValue(receiver.Affixes, maps)

	return data, data(accessors)

}
