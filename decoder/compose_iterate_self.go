package decoder

type ComposeIterateSelf[Target any] struct {
	DecoderT DecoderT[Target]
}

func (this ComposeIterateSelf[Target]) IterateT(yield func(DecoderT[Target]) bool) {

	yield(this.DecoderT)
}
