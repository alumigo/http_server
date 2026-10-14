package encoder

import (
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
)

type HeaderBody[Type any] struct {
	Header EncoderT[Type]
	Body   EncoderT[Type]

	ComposeFromTyped[Type]
	ComposeIterateFromTyped[Type]
}

func NewHeaderBody[Type any](
	header EncoderT[Type],
	body EncoderT[Type],
) *HeaderBody[Type] {

	instance := &HeaderBody[Type]{
		Header: header,
		Body:   body,
	}
	instance.ComposeFromTyped.EncoderT = instance
	instance.ComposeIterateFromTyped.EncoderT = instance

	return instance
}

func (receiver *HeaderBody[Data]) Components() []component.Component {

	result := []component.Component{}

	if receiver.Header != nil {
		result = append(result, receiver.Header.Components()...)
	}
	if receiver.Body != nil {
		result = append(result, receiver.Body.Components()...)
	}

	return result
}

func (receiver *HeaderBody[Data]) ContentTypes() []contenttype.MediaType {

	result := []contenttype.MediaType{}

	if receiver.Header != nil {
		result = append(result, receiver.Header.ContentTypes()...)
	}
	if receiver.Body != nil {
		result = append(result, receiver.Body.ContentTypes()...)
	}

	return result
}

func (this *HeaderBody[Target]) IterateT(yield func(EncoderT[Target]) bool) {

	if this.Header != nil {
		this.Header.IterateT(yield)
	}
	if this.Body != nil {
		this.Body.IterateT(yield)
	}
}

func (receiver *HeaderBody[Data]) EncodeT(
	parameter Parameter[Data],
) error {

	if receiver.Header != nil {

		err := receiver.Header.EncodeT(parameter)
		if err != nil {
			return err
		}
	}

	if receiver.Body != nil {

		err := receiver.Body.EncodeT(parameter)
		if err != nil {
			return err
		}
	}

	return nil

}
