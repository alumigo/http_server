package encoder

import (
	"github.com/goccy/go-json"
)

//
//type JsonOpt[Body any] func(o *JsonNative[Body])
//
//func JsonOptContentType(parameter contenttype.Parameters) JsonOpt[any] {
//
//	return func(j *JsonNative[any]) {
//		j.SetContentTypeParameter(parameter)
//	}
//}
//
//func JsonOptEncoding(encoding []json.EncodeOptionFunc) JsonOpt[any] {
//
//	return func(j *JsonNative[any]) {
//		j.EncodeOption = encoding
//	}
//}

type JsonNative[Body any] struct {
	EncodeOption []json.EncodeOptionFunc

	*ComposeJson[Body]

	WrapEncoder[Body]
}

func NewJsonNative[Body any](
	options ...JsonOpt[Body],
) *JsonNative[Body] {

	instance := &JsonNative[Body]{}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	//instance.SetContentTypeParameter(nil)
	instance.ComposeJson = NewComposeJson[Body](options...)
	//instance.ComposeContentType = NewComposeContentType()

	//for _, option := range options {
	//	option(instance)
	//}

	return instance
}

//func (receiver *JsonNative[Body]) SetContentTypeParameter(
//	parameter contenttype.Parameters,
//) {
//
//	_ = receiver.contentType.SetT([]contenttype.MediaType{
//		{
//			Type:       "application",
//			Subtype:    "json",
//			Parameters: parameter,
//		},
//	})
//}

//func (receiver *JsonNative[Body]) ContentTypes() []contenttype.MediaType {
//
//	return receiver.contentType.GetT()
//}
//
//func (receiver *JsonNative[Body]) Component() component.Component {
//
//	return component.Body
//
//}

func (receiver *JsonNative[Body]) EncodeT(
	parameter Parameter[Body],
) error {

	parameter.Writer.Header().Set("content-type", parameter.ContentType.String())

	encoder := json.NewEncoder(parameter.Writer)
	return encoder.EncodeContext(parameter.Context, parameter.Data, receiver.EncodeOption...)

}

//
//func (receiver *JsonNative[Body]) Encode2(
//	parameter Parameter[Body],
//) error {
//
//	d := parameter.Data
//
//	if header, ok := any(d).(body.Header); ok {
//		err := HeaderEncode(parameter.Writer, header.Header())
//
//		if err != nil {
//			return err
//		}
//	}
//
//	err := StatusEncode(parameter.Writer, parameter.StatusCode)
//	if err != nil {
//		return err
//	}
//
//	encoder := json.NewEncoder(parameter.Writer)
//	return encoder.EncodeContext(parameter.Context, parameter.Data, receiver.EncodeOption...)
//
//}
