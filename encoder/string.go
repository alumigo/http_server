package encoder

import (
	"errors"

	"github.com/aeralia/content_type/content_types"
	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
)

type String[Data string | *string | []byte] struct {
	content_types.ContentTypesGetter

	WrapEncoder[Data]
}

func NewString[Data string | *string | []byte](
	contentType []contenttype.MediaType,
) *String[Data] {

	instance := &String[Data]{
		ContentTypesGetter: content_types.New(contentType),
	}

	instance.WrapEncoder = WrapEncoder[Data]{
		ComposeEncoderT: instance,
	}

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
