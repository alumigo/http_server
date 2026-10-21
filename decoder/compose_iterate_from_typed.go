package decoder

type ComposeIterateFromTyped[Target any] struct {
	DecoderT Decoder[Target]
}

func (this ComposeIterateFromTyped[Target]) IterateAny(yield func(DecoderAny) bool) {

	this.DecoderT.Iterate(func(e Decoder[Target]) bool {
		return yield(e)
	})
}
