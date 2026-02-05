package encoder

import (
	"github.com/aeralia/http_server/component"
	"github.com/bytedance/sonic"
	"github.com/elnormous/contenttype"
)

type JsonSonic[Body any] struct {
	mediaType contenttype.MediaType
	sonic     sonic.API

	WrapEncoder[Body]
}

func NewJsonSonicDefault[Body any]() *JsonSonic[Body] {

	return NewJsonSonic[Body](
		sonic.ConfigFastest,
		//[]option.CompileOption{
		//	option.WithCompileRecursiveDepth(8),
		//	option.WithCompileMaxInlineDepth(8),
		//},
	)
}

func NewJsonSonic[Body any](
	options sonic.API,
	// compilationOptions []option.CompileOption,
) *JsonSonic[Body] {

	instance := &JsonSonic[Body]{
		sonic: options,
	}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	//var b Body
	//err := sonic.Pretouch(reflect.TypeOf(b), compilationOptions...)
	//if err != nil {
	//	return nil, err
	//}

	instance.SetContentTypeParameter(nil)

	return instance
}

func (receiver *JsonSonic[Body]) SetContentTypeParameter(
	parameter contenttype.Parameters,
) {

	receiver.mediaType = contenttype.MediaType{
		Type:       "application",
		Subtype:    "json",
		Parameters: parameter,
	}
}

func (receiver *JsonSonic[Body]) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{receiver.mediaType}
}

func (receiver *JsonSonic[Body]) Component() component.Component {

	return component.Body

}

func (receiver *JsonSonic[Body]) EncodeT(
	param Parameter[Body],
) error {

	// TODO ADD context handling
	param.Writer.Header().Set("Content-Type", param.ContentType.String())

	enc := receiver.sonic.NewEncoder(param.Writer)
	return enc.Encode(param.Data)

}
