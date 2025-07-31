package http_server_response_container

type StdResponseContainer[Res any] struct {
	Value Res
}

func NewStdResponseContainer[Res any](
	response Res,
) *StdResponseContainer[Res] {
	return &StdResponseContainer[Res]{
		Value: response,
	}
}

func (receiver *StdResponseContainer[Res]) SetResponse(res Res) {
	receiver.Value = res
}

func (receiver *StdResponseContainer[Res]) Response() Res {
	return receiver.Value
}
