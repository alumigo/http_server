package http_server_decoder

import (
	"github.com/aeralia/conversion/conversion"
)

type Parsers struct {
	parsers []conversion.Convertible
}

func NewParsers(
	convertable []conversion.Convertible,
) *Parsers {
	return &Parsers{
		parsers: convertable,
	}
}

func (receiver *Parsers) AddParser(parsers []conversion.Convertible) {

	receiver.parsers = append(receiver.parsers, parsers...)
}
