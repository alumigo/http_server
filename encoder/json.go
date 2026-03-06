package encoder

import (
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/component"
	"github.com/elnormous/contenttype"
	"github.com/goccy/go-json"
)

type JsonOpt[Body any] func(o *Json[Body])

func JsonOptContentType(parameter contenttype.Parameters) JsonOpt[any] {

	return func(j *Json[any]) {
		j.SetContentTypeParameter(parameter)
	}
}

func JsonOptEncoding(encoding []json.EncodeOptionFunc) JsonOpt[any] {

	return func(j *Json[any]) {
		j.EncodeOption = encoding
	}
}

type Json[Body any] struct {
	mediaType    contenttype.MediaType
	EncodeOption []json.EncodeOptionFunc
	header       *Header

	WrapEncoder[Body]
}

//func NewJson[BodyT io.Output[Data], Data any]() *Json[BodyT, Data] {
//
//	return NewJsonWithParameter[BodyT, Data](
//		contenttype.Parameters{},
//		[]json.EncodeOptionFunc{
//			json.UnorderedMap(),
//			json.DisableHTMLEscape(),
//		},
//	)
//}

func NewJson[Body any](
	options ...JsonOpt[Body],
) *Json[Body] {

	instance := &Json[Body]{
		header: NewHeader(),
	}

	instance.WrapEncoder = WrapEncoder[Body]{
		ComposeEncoderT: instance,
	}

	instance.SetContentTypeParameter(nil)

	for _, option := range options {
		option(instance)
	}

	return instance
}

func (receiver *Json[Body]) SetContentTypeParameter(
	parameter contenttype.Parameters,
) {

	receiver.mediaType = contenttype.MediaType{
		Type:       "application",
		Subtype:    "json",
		Parameters: parameter,
	}
}

func (receiver *Json[Body]) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{receiver.mediaType}
}

func (receiver *Json[Body]) Component() component.Component {

	return component.Body

}

func (receiver *Json[Body]) EncodeT(
	parameter Parameter[Body],
) error {

	//d := parameter.Data
	parameter.Writer.Header().Set("content-type", receiver.mediaType.String())

	//h := http.Header{}

	//if header, ok := any(d).(body.Header); ok {
	//
	//	for k, hhh := range header.Header() {
	//		for _, z := range hhh {
	//			parameter.Writer.Header().Add(k, z)
	//		}
	//	}
	//
	//}

	//err := StatusEncode(parameter.Writer, parameter.StatusCode)
	//if err != nil {
	//	return err
	//}

	//errz := HeaderEncode(parameter.Writer, h)
	//if errz != nil {
	//	return err
	//}

	encoder := json.NewEncoder(parameter.Writer)
	return encoder.EncodeContext(parameter.Context, parameter.Data, receiver.EncodeOption...)

}

func (receiver *Json[Body]) Encode2(
	parameter Parameter[Body],
) error {

	d := parameter.Data

	if header, ok := any(d).(body.Header); ok {
		err := HeaderEncode(parameter.Writer, header.Header())

		if err != nil {
			return err
		}
	}

	err := StatusEncode(parameter.Writer, parameter.StatusCode)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(parameter.Writer)
	return encoder.EncodeContext(parameter.Context, parameter.Data, receiver.EncodeOption...)

}
