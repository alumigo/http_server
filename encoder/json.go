package encoder

import (
	"github.com/aeralia/http_server/body"
	"github.com/aeralia/http_server/component"
	"github.com/aeralia/http_server/io"
	"github.com/elnormous/contenttype"
	"github.com/goccy/go-json"
)

type JsonOpt[Body io.Output[Data], Data any] func(o *Json[Body, Data])

func JsonOptContentType(parameter contenttype.Parameters) JsonOpt[io.Output[any], any] {

	return func(j *Json[io.Output[any], any]) {
		j.SetContentTypeParameter(parameter)
	}
}

func JsonOptEncoding(encoding []json.EncodeOptionFunc) JsonOpt[io.Output[any], any] {

	return func(j *Json[io.Output[any], any]) {
		j.EncodeOption = encoding
	}
}

type Json[Body io.Output[Data], Data any] struct {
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

func NewJson[Body io.Output[Data], Data any](
	options ...JsonOpt[Body, Data],
) *Json[Body, Data] {

	instance := &Json[Body, Data]{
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

func (receiver *Json[Body, Data]) SetContentTypeParameter(
	parameter contenttype.Parameters,
) {

	receiver.mediaType = contenttype.MediaType{
		Type:       "application",
		Subtype:    "json",
		Parameters: parameter,
	}
}

func (receiver *Json[Body, Data]) ContentTypes() []contenttype.MediaType {

	return []contenttype.MediaType{receiver.mediaType}
}

func (receiver *Json[Body, Data]) Component() component.Component {

	return component.Body

}

func (receiver *Json[Body, Data]) EncodeT(
	parameter Parameter[Body],
) error {

	d := parameter.Data
	parameter.Writer.Header().Set("content-type", receiver.mediaType.String())

	//h := http.Header{}

	if header, ok := any(d).(body.Header); ok {

		for k, hhh := range header.Header() {
			for _, z := range hhh {
				parameter.Writer.Header().Add(k, z)
			}
		}

	}

	err := StatusEncode(parameter.Writer, parameter.StatusCode)
	if err != nil {
		return err
	}

	//errz := HeaderEncode(parameter.Writer, h)
	//if errz != nil {
	//	return err
	//}

	encoder := json.NewEncoder(parameter.Writer)
	return encoder.EncodeContext(parameter.Context, d.Output(), receiver.EncodeOption...)

}

func (receiver *Json[Body, Data]) Encode2(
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
	return encoder.EncodeContext(parameter.Context, d.Output(), receiver.EncodeOption...)

}
