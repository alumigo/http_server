package decoder

type ComposeIterateSelf[Target any] struct {
	DecoderT Decoder[Target]
}

func (this ComposeIterateSelf[Target]) Iterate(yield func(Decoder[Target]) bool) {

	yield(this.DecoderT)
}
