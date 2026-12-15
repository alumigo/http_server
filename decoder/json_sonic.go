package decoder

import (
	io2 "io"
	"net/http"

	"github.com/alumigo/container"
	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/alumigo/http_server/data"
	"github.com/alumigo/http_server/errors"
	"github.com/bytedance/sonic/ast"
	"github.com/elnormous/contenttype"
)

type JsonSonic struct {
	ComposeDecoder[func(container.MapGetValue) error]
	ComposeContentTypes

	Option   ast.SearchOptions
	errorLog func(error)
}

func NewJsonSonic(
	option ast.SearchOptions,
	errorLog func(error),
) *JsonSonic {

	result := &JsonSonic{
		Option:   option,
		errorLog: errorLog,
	}

	result.ComposeDecoder.Decoder = result
	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.Json,
	}

	return result
}

func NewJsonSonicDefault() *JsonSonic {

	return NewJsonSonic(
		ast.SearchOptions{
			ValidateJSON:   false,
			ConcurrentRead: false,
		},
		// no operation error log
		// it is just input error, treat as empty assignment
		func(error) {},
	)
}

func (this *JsonSonic) Component() component.Component {

	return component.Body

}

func (this *JsonSonic) Decode(
	req *http.Request,
	Data func(container.MapGetValue) error,
) (func(container.MapGetValue) error, error) {

	bytes, err := io2.ReadAll(req.Body)
	if err != nil {
		return nil, errors.NewInputOrNil(err)
	}

	var src *data.Json
	src, err = data.NewJson(bytes, this.Option, this.errorLog)
	if err != nil {
		return nil, errors.NewInputOrNil(err)
	}

	return Data, Data(src)
}
