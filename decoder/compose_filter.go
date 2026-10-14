package decoder

type ComposeFilter[Target any] struct {
	DecoderT[Target]
}

func (this ComposeFilter[Target]) Filter(
	fn func(Decoder) (bool, error),
) (Decoder, bool, error) {

	ok, err := fn(this.DecoderT)
	if !ok || err != nil {
		return nil, ok, err
	}

	return this.DecoderT, true, nil
}

func (this ComposeFilter[Target]) FilterT(
	fn func(DecoderT[Target]) (bool, error),
) (DecoderT[Target], bool, error) {

	ok, err := fn(this.DecoderT)
	if !ok || err != nil {
		return nil, ok, err
	}

	return this.DecoderT, true, nil
}
