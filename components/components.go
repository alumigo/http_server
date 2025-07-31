package http_server_components

import (
	"github.com/aeralia/http_server/component"
	"github.com/samber/lo"
)

var ComponentsAll = []http_server_component.Component{
	http_server_component.Method,
	http_server_component.Path,
	http_server_component.Header,
	http_server_component.Query,
	http_server_component.Body,
}

type Components []http_server_component.Component

func (this Components) Match(src http_server_component.Component) bool {

	return lo.Contains(this, src)
}
