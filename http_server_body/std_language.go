package http_server_body

import (
	"golang.org/x/text/language"
)

type StdLanguage struct {
	defaults language.Tag
	selected language.Tag
}

func NewStdLanguage(
	defaults language.Tag,
) *StdLanguage {
	return &StdLanguage{
		//list:     list,
		defaults: defaults,
		selected: defaults,
	}
}

func (this *StdLanguage) Clone() *StdLanguage {

	return NewStdLanguage( /*this.list,*/ this.defaults)
}

func (this *StdLanguage) Language() language.Tag {

	return this.selected
}

//func (this *StdLanguage) Languages() []language.tag {
//
//	return this.list
//}

func (this *StdLanguage) SetLanguage(item language.Tag) {

	this.selected = item

	//this.selected = lo.FindOrElse(this.list, this.defaults, func(val language.tag) bool {
	//	return val == item
	//})
}
