package http_server_encoder

import (
	"fmt"
	"github.com/aeralia/content_type/content_types"
	"net/http"
)

type Header struct {
	content_types.All
	//ContentType contenttype.ContentType
}

func NewHeader( /*contentType contenttype.ContentType*/ ) *Header {
	return &Header{
		//ContentType: contentType,
	}
}

func (receiver *Header /*[reflection]*/) Encode(
	parameter Parameter[http.Header],
) error {

	return parameter.Data.Write(parameter.Writer)
}

//func (receiver *Header[reflection]) Encode(writer http.ResponseWriter, response body.Body[reflection]) error {
//
//	header, ok := any(response.Get()).(body.Header)
//	if ok {
//		//header.Header().
//		return header.Header().Write(writer)
//	}
//
//	return nil
//}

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
