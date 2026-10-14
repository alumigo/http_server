package decoder

func ToDecoders[Target any](decoders []DecoderT[Target]) []Decoder {

	result := make([]Decoder, len(decoders))

	for i := range decoders {

		result[i] = decoders[i]
	}

	return result
}
