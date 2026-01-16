package container

type StdRequestContainer[Req any] struct {
	Value Req
}

func NewStdRequestContainer[Req any](
	request Req,
) *StdRequestContainer[Req] {
	return &StdRequestContainer[Req]{
		Value: request,
	}
}

func (receiver *StdRequestContainer[Req]) SetRequestT(req Req) {
	receiver.Value = req
}

func (receiver *StdRequestContainer[Req]) RequestT() Req {
	return receiver.Value
}
