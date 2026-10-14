package decoder

type ComposeIterateFromTyped[Target any] struct {
	DecoderT DecoderT[Target]
}

func (this ComposeIterateFromTyped[Target]) Iterate(yield func(Decoder) bool) {

	this.DecoderT.IterateT(func(e DecoderT[Target]) bool {
		return yield(e)
	})
}
