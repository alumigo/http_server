package encoder

import (
	"net/http"
	"testing"

	"github.com/alumigo/content_type"
	"github.com/alumigo/http_server/component"
	"github.com/elnormous/contenttype"
	"github.com/stretchr/testify/assert"
)

type TestAcceptableEncoder[Data any] struct {
	ComposeContentTypes
	ComposeFromTyped[Data]
	//ComposeIterateSelf[Data]
	//ComposeIterateFromTyped[Data]

	name         string
	components   component.Component
	contentTypes []contenttype.MediaType
}

func NewTestAcceptableEncoder[Data any](
	name string,
	components component.Component,
	contentTypes []contenttype.MediaType,
) *TestAcceptableEncoder[Data] {

	instance := &TestAcceptableEncoder[Data]{
		name:         name,
		components:   components,
		contentTypes: contentTypes,
	}

	instance.ComposeFromTyped.Encoder = instance
	//instance.ComposeIterateSelf.Encoder = instance
	//instance.ComposeIterateFromTyped.Encoder = instance

	instance.ComposeContentTypes = contentTypes

	return instance
}

func (receiver *TestAcceptableEncoder[Data]) Component() component.Component {

	return receiver.components

}

func (receiver *TestAcceptableEncoder[Data]) Encode(
	parameter Parameter[Data],
) error {

	return nil

}

func TestAcceptable(t *testing.T) {

	tests := []struct {
		name             string
		query            string
		argumentEncoders []Encoder[any]
		argumentRequest  *http.Request
		expect           func([]Encoder[any]) EncodersAcceptableMediaTypeResult[any]
		error            error
	}{
		{
			name: "simple",
			argumentEncoders: []Encoder[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Json}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "application/json")
				return request
			}(),
			expect: func(encoders []Encoder[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  content_type.Json,
					Parameters: contenttype.Parameters{},
					Header:     Encoders[any](nil),
					Body:       encoders[0],
				}
			},
		},
		{
			name: "multi */* #1",
			argumentEncoders: []Encoder[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Json}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Yaml}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Html}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "*/*")
				return request
			}(),
			expect: func(encoders []Encoder[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  content_type.Json,
					Parameters: contenttype.Parameters{},
					Header:     Encoders[any](nil),
					Body:       encoders[0],
				}
			},
		},
		{
			name: "multi */* #2",
			argumentEncoders: []Encoder[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Html}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Json}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.Yaml}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "*/*")
				return request
			}(),
			expect: func(encoders []Encoder[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  content_type.Html,
					Parameters: contenttype.Parameters{},
					Header:     Encoders[any](nil),
					Body:       encoders[0],
				}
			},
		},
		{
			name: "multi */* with param",
			argumentEncoders: Encoders[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.HtmlUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.JsonUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.YamlUtf8}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "*/*")
				return request
			}(),
			expect: func(encoders Encoders[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  content_type.HtmlUtf8,
					Parameters: contenttype.Parameters{},
					Header:     Encoders[any](nil),
					Body:       encoders[0],
				}
			},
		},
		{
			name: "multi many with param",
			argumentEncoders: Encoders[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.JsonUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.YamlUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.HtmlUtf8}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
				return request
			}(),
			expect: func(encoders Encoders[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  content_type.HtmlUtf8,
					Parameters: contenttype.Parameters{},
					Header:     Encoders[any](nil),
					Body:       encoders[2],
				}
			},
		},
		{
			name: "not found",
			argumentEncoders: Encoders[any]{
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.JsonUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.YamlUtf8}),
				NewTestAcceptableEncoder[any]("json body", []component.Component{component.Body}, []contenttype.MediaType{content_type.HtmlUtf8}),
			},
			argumentRequest: func() *http.Request {
				request := &http.Request{}
				request.Header = make(http.Header)
				request.Header.Set("Accept", "application/xml")
				return request
			}(),
			expect: func(encoders Encoders[any]) EncodersAcceptableMediaTypeResult[any] {
				return EncodersAcceptableMediaTypeResult[any]{
					MediaType:  contenttype.MediaType{},
					Parameters: contenttype.Parameters{},
					Header:     Encoder[any](nil),
					Body:       Encoder[any](nil),
				}
			},
		},
	}

	for _, Test := range tests {

		t.Run(Test.name, func(t *testing.T) {

			acceptable := NewAcceptable[any](Test.argumentEncoders)
			result, err := acceptable.Get(Test.argumentRequest)

			assert.NoError(t, err)
			assert.Equal(t, Test.expect(Test.argumentEncoders), result)

		})

	}
}
