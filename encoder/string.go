package encoder

import (
	"errors"

	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type String[Data string | *string | []byte] struct {
	ComposeContentTypes
	ComposeFromTyped[Data]
}

func NewString[Data string | *string | []byte](
	contentTypes []contenttype.MediaType,
) *String[Data] {

	instance := &String[Data]{}

	instance.ComposeFromTyped.Encoder = instance

	instance.ComposeContentTypes = contentTypes

	return instance
}

func (receiver *String[Data]) Component() component.Component {

	return component.Body

}

func (receiver *String[Data]) Encode(
	parameter Parameter[Data],
) error {

	var bytes []byte
	{
		switch value := any(parameter.Data).(type) {
		case string:
			bytes = []byte(value)
		case []byte:
			bytes = value
		default:
			return errors.New("target is not convertible to a string")
		}
	}

	_, err := parameter.Writer.Write(bytes)
	return err

}
