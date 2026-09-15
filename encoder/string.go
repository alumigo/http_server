package encoder

import (
	"errors"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type String[Data string | *string | []byte] struct {
	ComposeContentTypes
	WrapEncoder[Data]
}

func NewString[Data string | *string | []byte](
	contentTypes []contenttype.MediaType,
) *String[Data] {

	instance := &String[Data]{}

	instance.WrapEncoder = WrapEncoder[Data]{
		ComposeEncoderT: instance,
	}
	instance.ComposeContentTypes = contentTypes

	return instance
}

func (receiver *String[Data]) Component() component.Component {

	return component.Body

}

func (receiver *String[Data]) EncodeT(
	parameter Parameter[Data],
) error {

	var bytes []byte
	{
		switch value := any(parameter.Data).(type) {
		case string:
			bytes = []byte(value)
		case *string:
			bytes = []byte(*value)
		case []byte:
			bytes = value
		default:
			return errors.New("target is not convertible to a string")
		}
	}

	parameter.Writer.Header().Set("Content-Type", parameter.ContentType.String())

	_, err := parameter.Writer.Write(bytes)
	return err

}
