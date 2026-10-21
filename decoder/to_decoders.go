package decoder

func ToDecoders[Target any](decoders []Decoder[Target]) []DecoderAny {

	result := make([]DecoderAny, len(decoders))

	for i := range decoders {

		result[i] = decoders[i]
	}

	return result
}
