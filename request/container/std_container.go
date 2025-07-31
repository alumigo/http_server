package http_server_request_container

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

func (receiver *StdRequestContainer[Req]) SetRequest(req Req) {
	receiver.Value = req
}

func (receiver *StdRequestContainer[Req]) Request() Req {
	return receiver.Value
}
