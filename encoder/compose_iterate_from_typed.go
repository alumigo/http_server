package encoder

type ComposeIterateFromTyped[Target any] struct {
	EncoderT Encoder[Target]
}

func (this ComposeIterateFromTyped[Target]) IterateAny(yield func(EncoderAny) bool) {

	this.EncoderT.Iterate(func(e Encoder[Target]) bool {
		return yield(e)
	})
}
