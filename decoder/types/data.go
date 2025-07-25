package types

type Type string

const (
	Query  Type = "query"
	Body   Type = "body"
	Header Type = "header"
	Path   Type = "path"
	Method Type = "method"
)

func All() [5]Type {
	return [5]Type{Query, Body, Header, Path, Method}
}

func (t Type) String() string {
	return string(t)
}
