package decoder

import (
	"net/http"

	"github.com/aeralia/content_type/content_type"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/value/container"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type MultipartOpt func(*Multipart)

func MultipartOptAffixes(affixes [][2]rune) MultipartOpt {
	return func(m *Multipart) {
		m.Affixes = container.NewHttpAffixes(affixes)
	}
}
func MultipartOptMaxMemory(maxMemory int64) MultipartOpt {
	return func(m *Multipart) {
		m.MaxMemory = maxMemory
	}
}

type Multipart struct {
	ComposeInitializeNoop

	Affixes   *container.HttpAffixes
	MaxMemory int64

	ComposeDecoder[func(container.MapGetValue) error]
	ComposeContentTypes
}

func NewMultipart(
	option ...MultipartOpt,
) *Multipart {

	option = append([]MultipartOpt{
		MultipartOptAffixes([][2]rune{{'[', ']'}}),
		MultipartOptMaxMemory(32 << 20),
	}, option...)

	result := &Multipart{}
	result.ComposeDecoder = ComposeDecoder[func(container.MapGetValue) error]{
		result,
	}
	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.Multipart,
	}

	for _, opt := range option {
		opt(result)
	}

	return result
}

func (receiver *Multipart) Source() component.Component {

	return component.Body
}

func (receiver *Multipart) DecodeT(
	// rr Request,
	req *http.Request,
	data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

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

	accessors := container.NewHttpFrom2Map(receiver.Affixes, maps)

	return data, data(accessors)

}
