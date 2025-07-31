package components

import (
	"github.com/aeralia/http_server/component"
	"github.com/samber/lo"
)

var ComponentsAll = []component.Component{
	component.Method,
	component.Path,
	component.Header,
	component.Query,
	component.Body,
}

type Components []component.Component

func (this Components) Match(src component.Component) bool {

	return lo.Contains(this, src)
}
