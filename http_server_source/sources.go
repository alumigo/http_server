package http_server_source

import "github.com/samber/lo"

var SourcesAll = []Source{
	Method,
	Path,
	Header,
	Query,
	Body,
}

type Sources []Source

func (this Sources) Match(src Source) bool {

	return lo.Contains(this, src)
}
