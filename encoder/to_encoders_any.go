package encoder

func ToEncodersAny[Target any](decoders []Encoder[Target]) []EncoderAny {

	result := make([]EncoderAny, len(decoders))
	for i := range decoders {
		result[i] = decoders[i]
	}
	return result
}
