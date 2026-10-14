package encoder

type ComposeIterateFromTyped[Target any] struct {
	EncoderT EncoderT[Target]
}

func (this ComposeIterateFromTyped[Target]) Iterate(yield func(Encoder) bool) {

	this.EncoderT.IterateT(func(e EncoderT[Target]) bool {
		return yield(e)
	})
}
