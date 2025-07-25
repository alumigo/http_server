package decoders

import (
	"github.com/aeralia/http_server/decoder"
	"github.com/samber/lo"
)

func ToAny[Type any](decoders []decoder.Decoder[Type]) []decoder.Decoder[any] {

	return lo.Map(decoders, func(item decoder.Decoder[Type], index int) decoder.Decoder[any] {
		return decoder.NewAny(item)
	})
}
