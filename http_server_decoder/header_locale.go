package http_server_decoder

import (
	"github.com/aeralia/http_server/http_server_body"
	"github.com/aeralia/http_server/http_server_source"
	"github.com/elnormous/contenttype"
	"golang.org/x/text/language"
	"net/http"
)

type HeaderLanguage[Type http_server_body.Language] struct {
	options []language.MatchOption
	//languages       []language.tag
	//defaultLanguage language.tag
}

func NewHeaderLanguage[Type http_server_body.Language]() *HeaderLanguage[Type] {

	//eng := language.English
	return NewHeaderLanguageParameter[Type](nil)
}

func NewHeaderLanguageParameter[Type http_server_body.Language](
	options []language.MatchOption,
	// languages []language.tag,
	// defaultLanguage language.tag,
) *HeaderLanguage[Type] {

	return &HeaderLanguage[Type]{
		options: options,
		//languages:       languages,
		//defaultLanguage: defaultLanguage,
	}
}

func (receiver *HeaderLanguage[Type]) Source() http_server_source.Source {

	return http_server_source.Header
}
func (receiver *HeaderLanguage[Type]) ContentTypes() []contenttype.MediaType {

	//return []contenttype.MediaType{contenttype.NewMediaType("*/*")}
	return nil
}

func (receiver *HeaderLanguage[Type]) Criteria(http.Request) bool {

	return true
}

//func (receiver HeaderLanguage) Get(req *http.Request) (accessor.Accessor, error) {
//
//	maps := accessor.UrlValue(req.URL.HeaderLanguage())
//	accessors := accessor.FromFormValue(receiver.Affixes, maps)
//
//	return accessors, nil
//
//}

func (receiver *HeaderLanguage[Type]) Decode(req *http.Request, data Type) (result Type, err error) {

	//languages := data.Languages()

	//m := language.NewMatcher(languages, receiver.options...)
	//desired, _, err := language.ParseAcceptLanguage("en-GB;q=1.0, fr-DE;q=0.9, fr-CA;q=0.8, en-DE;q=0.7")
	//if err != nil {
	//	// TODO REFACTOR OR HANDLE ADD OPTION TO SUPRESS
	//	return result, err
	//}
	//tag, _, _ := m.Match(desired...)

	//data.SetLanguage(tag)

	return data, err
}
