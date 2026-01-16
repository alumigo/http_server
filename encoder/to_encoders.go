package encoder

func ToEncoders[Target any](decoders []EncoderT[Target]) []Encoder {

	result := make([]Encoder, len(decoders))
	for i := range decoders {
		result[i] = decoders[i]
	}
	return result
}
