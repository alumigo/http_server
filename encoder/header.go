package encoder

import (
	"fmt"
	"net/http"

	"github.com/aeralia/content_type/content_type"
	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

type Header struct {
	WrapEncoder[http.Header]
	ComposeContentTypes
}

func NewHeader() *Header {

	// TODO REMOVE
	var temp EncoderT[http.Header]
	temp = &Header{}
	_ = temp

	result := &Header{}
	result.WrapEncoder = WrapEncoder[http.Header]{
		ComposeEncoderT: result,
	}
	result.ComposeContentTypes = []contenttype.MediaType{
		content_type.All,
	}

	return result
}

func (receiver *Header) EncodeT(
	parameter Parameter[http.Header],
) error {

	return parameter.Data.Write(parameter.Writer)
}

func (receiver *Header) Component() component.Component {

	return component.Header
}

func HeaderEncode(writer http.ResponseWriter, header http.Header) error {

	if header == nil {
		return nil
	}

	return header.Write(writer)
}

func HeaderFromMap(header http.Header, maps map[string]any) error {

	for key, value := range maps {

		switch asserted := value.(type) {
		case fmt.Stringer:
			header.Add(key, asserted.String())
		case string:
			header.Add(key, asserted)
		case []string:
			for _, v := range asserted {
				header.Add(key, v)
			}
		default:
			return fmt.Errorf("TODO header value type not supported")
		}

	}

	return nil
}
