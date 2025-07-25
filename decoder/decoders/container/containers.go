package container

import "github.com/aeralia/http_server/decoder"

type DecodersGetter[Type any] interface {
	Decoders() []decoder.Decoder[Type]
}

type DecodersSetter[Type any] interface {
	SetDecoders([]decoder.Decoder[Type])
}

type DecodersContainer[Type any] interface {
	DecodersGetter[Type]
	DecodersSetter[Type]
}
