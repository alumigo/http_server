package http_server_source

type Source string

const (
	Method Source = "method"
	Path   Source = "path"
	Header Source = "header"
	Query  Source = "query"
	Body   Source = "body"
)

func (t Source) String() string {
	return string(t)
}

func (t Source) Match(src Source) bool {

	return t == src
}
