package request

import (
	"net/http"

	"github.com/aeralia/http_server/decoder"
)

type WrapRequestSubject[Req any] interface {
	ComposeHandlerT[Req]
}

type WrapRequest[Req any] struct {
	WrapRequestSubject[Req]
}

func (this *WrapRequest[Req]) Body() any {

	return this.BodyT()
}

func (this *WrapRequest[Req]) Decoders() []decoder.Decoder {

	return decoder.ToDecoders(this.DecodersT())
}

func (this *WrapRequest[Req]) Handle(req *http.Request) (any, error) {

	return this.HandleT(req)
}
