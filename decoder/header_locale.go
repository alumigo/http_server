package decoder

import (
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
	"golang.org/x/text/language"
	"net/http"
)

type HeaderLanguage[Type body.Language] struct {
	options []language.MatchOption
}

func NewHeaderLanguage[Type body.Language]() *HeaderLanguage[Type] {

	return NewHeaderLanguageParameter[Type](nil)
}

func NewHeaderLanguageParameter[Type body.Language](
	options []language.MatchOption,
) *HeaderLanguage[Type] {

	return &HeaderLanguage[Type]{
		options: options,
	}
}

func (receiver *HeaderLanguage[Type]) Source() component.Component {

	return component.Header
}

func (receiver *HeaderLanguage[Type]) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *HeaderLanguage[Type]) Criteria(http.Request) bool {

	return true
}

func (receiver *HeaderLanguage[Type]) Decode(req *http.Request, data Type) (result Type, err error) {

	return data, err
}
