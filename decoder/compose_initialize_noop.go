package http_server_decoder

type ComposeInitializeNoop[Target any] struct {
}

func (this ComposeInitializeNoop[Target]) Initialize(_ Target) error {
	return nil
}
