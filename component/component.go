package component

type Component string

const (
	Status Component = "status"
	Method Component = "method"
	Path   Component = "path"
	Header Component = "header"
	Query  Component = "query"
	Body   Component = "body"
)

func (t Component) String() string {
	return string(t)
}

func (t Component) Match(src Component) bool {

	return t == src
}
