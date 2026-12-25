package decoder

import (
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/elnormous/contenttype"
)

type Path struct {
	ComposeDecoder[func(container.GetAny) error]
}

func NewPath() (result *Path) {

	result = &Path{}

	result.ComposeDecoder.Decoder = result

	return result
}

func (receiver *Path) Component() component.Component {

	return component.Path
}

func (receiver *Path) ContentTypes() []contenttype.MediaType {

	return nil
}

func (receiver *Path) Decode(
	req *http.Request,
	Data func(container.GetAny) error,
) (
	func(container.GetAny) error,
	error,
) {

	return Data, Data(data.NewHttpPath(req))
}
