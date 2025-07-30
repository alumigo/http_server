package decoder

type ComposeInitializeNoop[Target any] struct {
}

func (this ComposeInitializeNoop[Target]) Initialize(_ Target) error {
	return nil
}
