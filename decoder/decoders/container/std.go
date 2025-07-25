package container

import "github.com/aeralia/http_server/decoder"

type StdDecodersContainer[Type any] struct {
	decoders []decoder.Decoder[Type]
}

func NewDecodersContainer[Type any](decoders []decoder.Decoder[Type]) *StdDecodersContainer[Type] {
	result := &StdDecodersContainer[Type]{}
	result.SetDecoders(decoders)
	return result
}

func (c *StdDecodersContainer[Type]) SetDecoders(decoders []decoder.Decoder[Type]) {
	c.decoders = decoders
}

func (c *StdDecodersContainer[Type]) Decoders() []decoder.Decoder[Type] {
	return c.decoders
}
