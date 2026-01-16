package container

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

func (receiver *StdResponseContainer[Res]) SetResponseT(res Res) {
	receiver.Value = res
}

func (receiver *StdResponseContainer[Res]) ResponseT() Res {
	return receiver.Value
}
