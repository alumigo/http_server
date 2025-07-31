package http_server_header

type StdHeaderContainer[Header any] struct {
	header Header
}

func NewStdHeaderContainer[Header any](
	header Header,
) *StdHeaderContainer[Header] {

	return &StdHeaderContainer[Header]{
		header: header,
	}
}

func (receiver *StdHeaderContainer[Header]) SetHeader(header Header) error {

	receiver.header = header
	return nil
}

func (receiver *StdHeaderContainer[Header]) Header() Header {

	return receiver.header
}
