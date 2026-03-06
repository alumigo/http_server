package encoder

import (
	"github.com/bytedance/sonic"
)

type JsonSonic[Body any] struct {
	//mediaType contenttype.MediaType
	sonic sonic.API

	WrapEncoder[Body]
	*ComposeJson[Body]
}

func NewJsonSonicDefault[Body any]() *JsonSonic[Body] {

	return NewJsonSonic[Body](
		sonic.ConfigFastest,
	)
}

func NewJsonSonic[Body any](
	Sonic sonic.API,
	options ...JsonOpt[Body],

	// compilationOptions []option.CompileOption,
) *JsonSonic[Body] {

	instance := &JsonSonic[Body]{
		sonic: Sonic,
	}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	//instance.SetContentTypeParameter(nil)
	instance.ComposeJson = NewComposeJson[Body](options...)
	//instance.ComposeContentType = NewComposeContentType()

	//var b Body
	//err := sonic.Pretouch(reflect.TypeOf(b), compilationOptions...)
	//if err != nil {
	//	return nil, err
	//}

	return instance
}

//
//func (receiver *JsonSonic[Body]) SetContentTypeParameter(
//	parameter contenttype.Parameters,
//) {
//
//	receiver.mediaType = contenttype.MediaType{
//		Type:       "application",
//		Subtype:    "json",
//		Parameters: parameter,
//	}
//}
//
//func (receiver *JsonSonic[Body]) ContentTypes() []contenttype.MediaType {
//
//	return []contenttype.MediaType{receiver.mediaType}
//}
//
//func (receiver *JsonSonic[Body]) Component() component.Component {
//
//	return component.Body
//
//}

func (receiver *JsonSonic[Body]) EncodeT(
	param Parameter[Body],
) error {

	// TODO ADD context handling
	param.Writer.Header().Set("Content-Type", param.ContentType.String())

	enc := receiver.sonic.NewEncoder(param.Writer)
	return enc.Encode(param.Data)

}
