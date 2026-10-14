package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
	"github.com/samber/lo"
)

type MultipartOpt func(*Multipart)

func MultipartOptAffixes(affixes [][2]rune) MultipartOpt {

	return func(m *Multipart) {

		m.Affixes = data.NewHttpAffixes(affixes)
	}
}

func MultipartOptMaxMemory(maxMemory int64) MultipartOpt {

	return func(m *Multipart) {

		m.MaxMemory = maxMemory
	}
}

type Multipart struct {
	//ComposeInitializeNoop

	Affixes   *data.HttpAffixes
	MaxMemory int64

	ComposeDecoder[func(container.MapGetValue) error]
	ComposeContentTypes
	//ComposeFilterRequest[func(container.MapGetValue) error]
	//ComposeFilter[func(container.MapGetValue) error]
	ComposeIterateSelf[func(container.MapGetValue) error]
	ComposeIterateFromTyped[func(container.MapGetValue) error]
}

func NewMultipart(
	option ...MultipartOpt,
) *Multipart {

	option = append([]MultipartOpt{
		MultipartOptAffixes([][2]rune{{'[', ']'}}),
		MultipartOptMaxMemory(32 << 20),
	}, option...)

	result := &Multipart{}
	result.ComposeDecoder.DecoderT = result
	//result.ComposeFilterRequest.DecoderT = result
	result.ComposeIterateSelf.DecoderT = result
	result.ComposeIterateFromTyped.DecoderT = result

	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.Multipart,
	}

	for _, opt := range option {
		opt(result)
	}

	return result
}

func (receiver *Multipart) Components() []component.Component {

	return []component.Component{
		component.Body,
	}
}

func (receiver *Multipart) DecodeT(
	req *http.Request,
	Data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

	err := req.ParseMultipartForm(receiver.MaxMemory)

	if err != nil {
		return Data, err
	}

	maps := make(map[string][]any, len(req.MultipartForm.File)+len(req.MultipartForm.Value))

	for key, values := range req.MultipartForm.Value {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}
	for key, values := range req.MultipartForm.File {
		maps[key] = append(maps[key], lo.ToAnySlice(values)...)
	}

	accessors := data.NewHttpFrom2Map(receiver.Affixes, maps)

	return Data, Data(accessors)

}
