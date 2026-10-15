package encoder

type ComposeIterateSelf[Target any] struct {
	EncoderT EncoderT[Target]
}

func (this ComposeIterateSelf[Target]) IterateT(yield func(EncoderT[Target]) bool) {

	yield(this.EncoderT)
}
