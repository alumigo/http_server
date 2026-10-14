package encoder

type ComposeIterateSelf[Target any] struct {
	EncoderT EncoderT[Target]
}

//
//func (this ComposeFilter[Target]) Filter(
//	fn func(Encoder) (bool, error),
//) (Encoder, bool, error) {
//
//	ok, err := fn(this.EncoderT)
//	if !ok || err != nil {
//		return nil, ok, err
//	}
//
//	return this.EncoderT, true, nil
//}
//
//func (this ComposeFilter[Target]) FilterT(
//	fn func(EncoderT[Target]) (bool, error),
//) (EncoderT[Target], bool, error) {
//
//	ok, err := fn(this.EncoderT)
//	if !ok || err != nil {
//		return nil, ok, err
//	}
//
//	return this.EncoderT, true, nil
//}
//
//func (this ComposeFilter[Target]) Flatten(
//	fn func(Encoder) (bool, error),
//) (Encoder, bool, error) {
//
//	ok, err := fn(this.EncoderT)
//	if !ok || err != nil {
//		return nil, ok, err
//	}
//
//	return this.EncoderT, true, nil
//}

func (this ComposeIterateSelf[Target]) IterateT(yield func(EncoderT[Target]) bool) {

	yield(this.EncoderT)
}
