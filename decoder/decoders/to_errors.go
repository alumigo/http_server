package decoders

import (
	"github.com/aeralia/http_server/decoder"
	"github.com/samber/lo"
)

func ToErrors[Type error](decoders []decoder.Decoder[Type]) []decoder.Decoder[error] {

	return lo.Map(decoders, func(item decoder.Decoder[Type], index int) decoder.Decoder[error] {
		return decoder.NewError(item)
	})
}
