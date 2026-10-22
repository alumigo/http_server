package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type Path struct {
	ComposeDecoder[func(container.MapGetValue) error]
	ComposeIterateSelf[func(container.MapGetValue) error]
	ComposeIterateFromTyped[func(container.MapGetValue) error]
}

func NewPath() (result *Path) {

	result = &Path{}

	result.ComposeDecoder.Decoder = result
	result.ComposeIterateSelf.Decoder = result
	result.ComposeIterateFromTyped.Decoder = result

	return result
}

func (receiver *Path) Components() []component.Component {

	return []component.Component{component.Path}
}

func (receiver *Path) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Path) Decode(
	req *http.Request,
	Data func(container.MapGetValue) error,
) (
	func(container.MapGetValue) error,
	error,
) {

	return Data, Data(data.NewHttpPath3(req))
}
