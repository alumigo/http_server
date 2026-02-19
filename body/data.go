package body

import (
	"net/http"

	"github.com/aeralia/validator/validator"
	"golang.org/x/text/language"
)

type Factory[T any] func() T

type Language interface {
	Language() language.Tag
	SetLanguage(language.Tag)
}

type LanguageResolvable interface {
	Language() language.Tag
	SetLanguage(language.Tag)
}

type ErrorLanguage interface {
	error
	Language() language.Tag
	SetLanguage(language.Tag)
	Unwrap() error
}

type Languages interface {
	Languages() []language.Tag
}

type Validatable interface {
	Validate() error
}

type Validatable2[Data any] interface {
	Validator() validator.ValidatorT[Data]
}

type Header interface {
	Header() http.Header
}

type (
	PathMutator[Data any] interface {
		SetBody(Data) error
	}
	PathAccessor[Data any] interface {
		Body() Data
	}
	PathContainer[Data any] interface {
		PathMutator[Data]
		PathAccessor[Data]
	}
)

type (
	QueryMutator[Data any] interface {
		SetQuery(Data) error
	}
	QueryAccessor[Data any] interface {
		Query() Data
	}
	QueryContainer[Data any] interface {
		QueryMutator[Data]
		QueryAccessor[Data]
	}
)

//type (
//	HeaderMutator[Data any] interface {
//		SetHeader(Data) error
//	}
//	HeaderAccessor[Data any] interface {
//		Header() Data
//	}
//	HeaderContainer[Data any] interface {
//		HeaderMutator[Data]
//		HeaderAccessor[Data]
//	}
//)

type (
	BodyMutator[Data any] interface {
		SetBody(Data) error
	}
	BodyAccessor[Data any] interface {
		Body() Data
	}
	BodyContainer[Data any] interface {
		BodyMutator[Data]
		BodyAccessor[Data]
	}
)
