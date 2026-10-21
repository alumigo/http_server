package encoder

type ComposeIterateSelf[Target any] struct {
	EncoderT Encoder[Target]
}

func (this ComposeIterateSelf[Target]) Iterate(yield func(Encoder[Target]) bool) {

	yield(this.EncoderT)
}
