package decoder

import (
	"github.com/aeralia/http_server/decoder/types"
	accessor "github.com/aeralia/value/value"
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

type Multipart struct {
	Affixes   accessor.Affixes
	MaxMemory int64
}

//func NewMultipartDefault(
//	maxMemory int64,
//) *Multipart {
//
//	return NewMultipart([][2]rune{{'[', ']'}}, maxMemory)
//}

func NewMultipart(
	//affixes [][2]rune,
	//maxMemory int64,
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

//func (receiver *Multipart) SetAffixes(Affixes [][2]rune) {
//
//	receiver.Affixes = Affixes
//}
//
//func (receiver *Multipart) Affixes() [][2]rune {
//
//	return receiver.Affixes
//}

func (receiver *Multipart) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{
		contenttype.NewMediaType("multipart/form-data"),
	}
}

func (receiver *Multipart) Initialize(target func(accessor.KeyValue) error) {

}

func (receiver *Multipart) Type() types.Type {

	return types.Body
}

func (receiver *Multipart) Decode(
	req *http.Request,
	data func(accessor.KeyValue) error,
) (func(accessor.KeyValue) error, error) {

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

	accessors := accessor.FromFormValue(receiver.Affixes, maps)

	//result := parsed.NewResult(req, accessors, receiver.reflection())

	//err = data.Set(accessors)

	return data, data(accessors)

}
